package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/sync/errgroup"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys/notices"
	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/enrollment"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/hashlist"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/worker"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/idempotency"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/telemetry"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/filesystem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/instrumented"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/webapp"
)

const drainTimeout = 30 * time.Second

type App struct {
	API         *httpapi.Server
	SetupToken  string
	log         *slog.Logger
	pool        *pgxpool.Pool
	accounts    *identity.Service
	objects     *objects.Service
	policy      *policy.Store
	scans       *worker.Worker
	attachments *attached.Service
	idempotency *idempotency.Store
	keyNotices  *notices.Service
	storage     storage.Driver
}

func Build(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, driver storage.Driver, links buckets.LinkPolicy, log *slog.Logger, reg prometheus.Registerer) (*App, error) {
	applied, err := database.Migrate(ctx, pool)
	if err != nil {
		return nil, err
	}
	if len(applied) > 0 {
		log.InfoContext(ctx, "applied migrations", "names", applied)
	}
	if err := authz.SyncBuiltInRoles(ctx, pool); err != nil {
		return nil, err
	}
	signer, err := signing.New(cfg.SecretKey.Reveal(), cfg.PreviousSecretKey.Reveal())
	if err != nil {
		return nil, err
	}
	vault, err := sealing.New(cfg.SecretKey.Reveal(), cfg.PreviousSecretKey.Reveal())
	if err != nil {
		return nil, err
	}
	for _, column := range []sealing.Column{apikeys.SealedS3Secrets, apikeys.SealedPreviousS3Secrets, attached.SealedCredentials, providers.SealedSecrets, twostep.SealedKeys} {
		resealed, err := vault.Reseal(ctx, pool, column)
		if err != nil {
			return nil, err
		}
		if resealed > 0 {
			log.InfoContext(ctx, "resealed stored credentials with the current secret key", "table", column.Table, "count", resealed)
		}
	}
	scanners, err := openScanners(ctx, cfg.Moderation)
	if err != nil {
		return nil, err
	}
	policyStore := policy.NewStore(pool, scanners)
	if err := policyStore.Start(ctx, cfg.Moderation.PublicExposure, cfg.Moderation.AttestationPermitted); err != nil {
		return nil, err
	}
	setupToken := identity.SetupToken(cfg.SetupToken.Reveal())
	contentURL := cfg.ContentURL.String()
	bucketService := buckets.New(pool, policyStore, links, contentURL)
	attachments, err := attached.New(ctx, pool, bucketService, policyStore, vault, cfg.Attachments, log)
	if err != nil {
		return nil, err
	}
	driver = attached.Driver{Driver: driver, Attached: attachments}
	scans, err := worker.New(pool, driver, policyStore, scanners, log, reg)
	if err != nil {
		return nil, err
	}
	signOn := openid.New(cfg.OIDCPrivate)
	identityProviders := providers.New(pool, vault, signOn, cfg.PublicURL.String(), passkeys.Host(cfg.PublicURL), log)
	keyStore, err := passkeys.New(pool, cfg.PublicURL, log)
	if err != nil {
		return nil, err
	}
	quotaService := quotas.New(pool, quotas.Defaults{Organization: quotas.FromConfig(cfg.OrganizationQuota), Personal: quotas.FromConfig(cfg.PersonalQuota)}, cfg.QuotaNotices)
	if err := quotaService.Start(ctx); err != nil {
		return nil, err
	}
	organizations := tenancy.New(pool, cfg.OrganizationsPerAccount)
	twoStep := twostep.New(pool, vault, cfg.PublicURL, passkeys.Host(cfg.PublicURL), log)
	a := &App{
		SetupToken:  setupToken,
		log:         log,
		pool:        pool,
		accounts:    identity.New(pool, organizations, cfg.Registration, setupToken, cfg.SessionTTL, identityProviders, signOn, twoStep, keyStore, log),
		objects:     objects.New(pool, bucketService, policyStore, driver, contentURL, cfg.MaxUploadBytes, log),
		policy:      policyStore,
		scans:       scans,
		attachments: attachments,
		idempotency: idempotency.New(pool),
		keyNotices:  notices.New(pool),
		storage:     driver,
	}
	authorizer, keys := authz.New(pool), apikeys.New(pool, vault)
	shareService := shares.New(pool, signer, policyStore, links, contentURL, cfg.SecureContent())
	files, err := webapp.Bundle()
	if err != nil {
		return nil, err
	}
	web, err := webapp.New(files, cfg.IsolatedContentOrigin())
	if err != nil {
		return nil, err
	}
	a.API, err = httpapi.New(cfg, httpapi.Services{
		Pool:          pool,
		Authorizer:    authorizer,
		Accounts:      a.accounts,
		Providers:     identityProviders,
		TwoStep:       twoStep,
		Passkeys:      keyStore,
		Tenancy:       organizations,
		Quotas:        quotaService,
		Access:        access.New(pool),
		APIKeys:       keys,
		KeyNotices:    a.keyNotices,
		Buckets:       bucketService,
		Objects:       a.objects,
		Attached:      attachments,
		Shares:        shareService,
		ShareSettings: settings.NewStore(pool),
		Policy:        policyStore,
		Cases:         cases.New(pool, policyStore, links),
		Scans:         scans,
		Signer:        signer,
		Idempotency:   a.idempotency,
		S3: &s3api.API{
			Keys: keys, Authorizer: authorizer, Buckets: bucketService, Objects: a.objects, Shares: shareService, Policy: policyStore, Hosts: cfg.S3Hosts(), Log: log,
		},
		Web: web,
		Ready: func(ctx context.Context) error {
			return errors.Join(pool.Ping(ctx), driver.Check(ctx))
		},
	}, log, reg)
	return a, err
}

func openScanners(ctx context.Context, cfg config.Moderation) ([]scan.Scanner, error) {
	var scanners []scan.Scanner
	if provider, found := enrollment.Find(cfg.HashProvider); found {
		if _, err := provider.Check(ctx); err != nil {
			return nil, fmt.Errorf("PARCEL_HASH_PROVIDER: %w", err)
		}
		scanners = append(scanners, provider)
	}
	if cfg.HashListFile != "" {
		list, err := hashlist.Open(cfg.HashListFile)
		if err != nil {
			return nil, fmt.Errorf("PARCEL_HASH_LIST_FILE: %w", err)
		}
		scanners = append(scanners, list)
	}
	if cfg.ClamAVAddr != "" {
		scanners = append(scanners, clamav.New(cfg.ClamAVAddr, cfg.ClamAVMaxBytes))
	}
	return scanners, nil
}

func (a *App) Scan(ctx context.Context) {
	a.scans.Drain(ctx)
}

func (a *App) SyncAttached(ctx context.Context) {
	a.attachments.Sync(ctx)
}

func (a *App) Maintain(ctx context.Context) {
	for name, task := range map[string]func(context.Context) error{
		"expire multipart uploads": a.objects.ExpireMultipart,
		"expire reserved space":    a.objects.ExpireReservations,
		"expire kept evidence":     a.objects.ExpireEvidence,
		"clean storage":            a.objects.CleanUp,
		"delete temporary files":   a.storage.DeleteTemporary,
		"delete expired sessions":  a.accounts.DeleteExpired,
		"delete idempotency keys":  a.idempotency.DeleteExpired,
		"note keys that end soon":  a.keyNotices.Give,
		"delete old audit events":  func(ctx context.Context) error { return audit.DeleteExpired(ctx, a.pool) },
	} {
		if err := task(ctx); err != nil && ctx.Err() == nil {
			a.log.ErrorContext(ctx, "maintenance task failed", "task", name, "error", err)
		}
	}
}

func OpenStorage(ctx context.Context, cfg config.Storage) (storage.Driver, error) {
	if cfg.Driver == config.StorageS3 {
		return s3.New(ctx, s3.Config{
			Endpoint: cfg.S3.Endpoint, Region: cfg.S3.Region, Bucket: cfg.S3.Bucket, Prefix: cfg.S3.Prefix,
			AccessKey: cfg.S3.AccessKey, SecretKey: cfg.S3.SecretKey.Reveal(), UsePathStyle: cfg.S3.UsePathStyle, SpoolDir: cfg.SpoolDir,
		})
	}
	return filesystem.New(cfg.Path)
}

func Run(ctx context.Context, cfg config.Config, log *slog.Logger, version string) error {
	stopTracing, err := telemetry.StartTracing(ctx, "parcel-server", version)
	if err != nil {
		return err
	}
	defer func() {
		flush, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := stopTracing(flush); err != nil {
			log.Warn("traces were not flushed", "error", err)
		}
	}()
	pool, err := database.Connect(ctx, cfg.DatabaseURL.Reveal(), cfg.DatabaseMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()
	driver, err := OpenStorage(ctx, cfg.Storage)
	if err != nil {
		return err
	}
	if err := driver.Check(ctx); err != nil {
		return fmt.Errorf("storage is not usable: %w", err)
	}
	reg := telemetry.NewRegistry(pool, version)
	a, err := Build(ctx, cfg, pool, instrumented.Wrap(driver, string(cfg.Storage.Driver), reg), settings.NewStore(pool), log, reg)
	if err != nil {
		return err
	}
	if err := a.announce(ctx, cfg); err != nil {
		return err
	}
	return a.serve(ctx, cfg, telemetry.MetricsServer(cfg.MetricsAddr, reg), version)
}

func (a *App) announce(ctx context.Context, cfg config.Config) error {
	claimed, err := a.accounts.Claimed(ctx)
	if err != nil {
		return err
	}
	if !claimed && cfg.SetupToken == "" {
		a.log.WarnContext(ctx, "no account exists yet; create the first one with this setup token", "setup_token", a.SetupToken)
	}
	if !cfg.ContentIsolated() {
		a.log.WarnContext(ctx, "PARCEL_CONTENT_URL is not a separate origin; uploaded files are only served as downloads")
	}
	if missing := cfg.MissingForOpenRegistration(); len(missing) > 0 {
		a.log.WarnContext(ctx, "registration stays closed although PARCEL_REGISTRATION is open, because new organizations would have no limit; set "+strings.Join(missing, " and "), "missing", missing)
	}
	p, err := a.policy.Current(ctx)
	if err != nil {
		return err
	}
	sharing := []any{"public_exposure", p.PublicExposure, "public_links", p.Exposure.PublicLinks, "signed_links", p.Exposure.SignedLinks, "reasons", p.Exposure.Reasons}
	if p.Exposure.PublicLinks && p.Exposure.SignedLinks {
		a.log.InfoContext(ctx, "public sharing is open", sharing...)
	} else {
		a.log.WarnContext(ctx, "public sharing is closed or limited; PARCEL_PUBLIC_EXPOSURE decides about it", sharing...)
	}
	if p.Attestation != nil && !p.AttestationPermitted {
		a.log.WarnContext(ctx, "the stored attestation opens nothing, because PARCEL_CLOUDFLARE_ATTESTATION is forbidden")
	}
	switch hasScanners := cfg.Moderation.ClamAVAddr != "" || cfg.Moderation.HashListFile != ""; {
	case !hasScanners && (p.ScanPublic || p.ScanPrivate):
		a.log.WarnContext(ctx, "the moderation policy asks for scans but no scanner is configured; unscanned files are shared only when public_exposure is allowed and public_without_scan is allow")
	case !hasScanners && p.Exposure.PublicLinks:
		a.log.WarnContext(ctx, "no scanner is configured; public files are not checked. Set PARCEL_CLAMAV_ADDR or PARCEL_HASH_LIST_FILE")
	}
	return nil
}

func (a *App) serve(ctx context.Context, cfg config.Config, metrics *http.Server, version string) error {
	api := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           a.API.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      time.Minute,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          slog.NewLogLogger(a.log.Handler(), slog.LevelWarn),
	}
	group, ctx := errgroup.WithContext(ctx)
	for name, server := range map[string]*http.Server{"api": api, "metrics": metrics} {
		listener, err := new(net.ListenConfig).Listen(ctx, "tcp", server.Addr)
		if err != nil {
			return fmt.Errorf("listen for %s: %w", name, err)
		}
		a.log.Info("listening", "server", name, "addr", listener.Addr().String(), "version", version)
		group.Go(func() error {
			if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
				return fmt.Errorf("serve %s: %w", name, err)
			}
			return nil
		})
		group.Go(func() error {
			<-ctx.Done()
			drain, cancel := context.WithTimeout(context.WithoutCancel(ctx), drainTimeout)
			defer cancel()
			return server.Shutdown(drain)
		})
	}
	group.Go(func() error {
		a.scans.Run(ctx)
		return nil
	})
	group.Go(func() error {
		a.attachments.Run(ctx)
		return nil
	})
	group.Go(func() error {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			a.Maintain(ctx)
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	})
	return group.Wait()
}
