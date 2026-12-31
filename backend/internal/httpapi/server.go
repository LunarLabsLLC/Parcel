package httpapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys/notices"
	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/worker"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/idempotency"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/ratelimit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/webapp"
)

const unreadBody = 5 * time.Second

type Services struct {
	Pool          *pgxpool.Pool
	Authorizer    *authz.Authorizer
	Accounts      *identity.Service
	Providers     *providers.Store
	TwoStep       *twostep.Store
	Passkeys      *passkeys.Store
	Tenancy       *tenancy.Service
	Access        *access.Service
	APIKeys       *apikeys.Service
	KeyNotices    *notices.Service
	Quotas        *quotas.Service
	Buckets       *buckets.Service
	Objects       *objects.Service
	Shares        *shares.Service
	ShareSettings *settings.Store
	Attached      *attached.Service
	Policy        *policy.Store
	Cases         *cases.Service
	Scans         *worker.Worker
	Signer        *signing.Signer
	Idempotency   *idempotency.Store
	S3            *s3api.API
	Web           *webapp.App
	Ready         func(context.Context) error
}

type Server struct {
	Services
	cfg          config.Config
	log          *slog.Logger
	mux          *http.ServeMux
	routes       []route
	sharePages   *http.ServeMux
	crossOrigin  *http.CrossOriginProtection
	general      *ratelimit.Limiter
	credentials  *ratelimit.Limiter
	devices      *ratelimit.Limiter
	allDevices   *ratelimit.Limiter
	deviceIPs    *ratelimit.Limiter
	attempts     *ratelimit.Limiter
	reports      *ratelimit.Limiter
	dryRuns      *ratelimit.Limiter
	unlocks      *ratelimit.Limiter
	linkUnlocks  *ratelimit.Limiter
	guessAlerts  *ratelimit.Limiter
	attachments  *ratelimit.Limiter
	hosts        []string
	requests     *prometheus.HistogramVec
	loginResults *prometheus.CounterVec
}

func New(cfg config.Config, services Services, log *slog.Logger, reg prometheus.Registerer) (*Server, error) {
	s := &Server{
		Services:    services,
		cfg:         cfg,
		log:         log,
		mux:         http.NewServeMux(),
		crossOrigin: http.NewCrossOriginProtection(),
		general:     ratelimit.New(cfg.RateLimit, int(cfg.RateLimit)*4),
		credentials: ratelimit.New(10.0/60, 10),
		devices:     ratelimit.New(10.0/3600, 10),
		allDevices:  ratelimit.New(30.0/60, 30),
		deviceIPs:   ratelimit.New(60.0/60, 60),
		attempts:    ratelimit.New(10.0/60, 10),
		reports:     ratelimit.New(1.0/120, 5),
		dryRuns:     ratelimit.New(0.5, 10),
		unlocks:     ratelimit.New(1.0/60, 5),
		linkUnlocks: ratelimit.New(1.0/30, 30),
		guessAlerts: ratelimit.New(1.0/3600, 1),
		attachments: ratelimit.New(10.0/60, 10),
		hosts:       cfg.Hosts(),
		requests: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "parcel_http_request_duration_seconds",
			Help:    "Duration of HTTP requests by route.",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 30, 120},
		}, []string{"method", "route", "status"}),
		loginResults: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "parcel_logins_total",
			Help: "Sign-in attempts with a password, a code or a passkey by result.",
		}, []string{"result"}),
	}
	if err := s.crossOrigin.AddTrustedOrigin(cfg.PublicURL.String()); err != nil {
		return nil, fmt.Errorf("trust public origin: %w", err)
	}
	if err := errors.Join(reg.Register(s.requests), reg.Register(s.loginResults)); err != nil {
		return nil, fmt.Errorf("register metrics: %w", err)
	}
	s.register()
	s.registerSharePages()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return otelhttp.NewHandler(s.observe(s.dispatch), "http.server")
}

func (s *Server) dispatch(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	if !slices.Contains(s.hosts, host) && s.S3.Owns(host) {
		if _, ok := s.general.Allow(ratelimit.ClientKey(reqctx.From(r.Context()).ClientIP), time.Now()); !ok {
			s.S3.SlowDown(w, r)
			return
		}
		s.S3.ServeHTTP(w, r)
		return
	}
	switch r.URL.Path {
	case "/healthz":
		transport.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	case "/readyz":
		s.ready(w, r)
		return
	}
	if !slices.Contains(s.hosts, host) {
		s.fail(w, r, problem.New(http.StatusMisdirectedRequest, "unknown_host",
			"This server does not answer for this host name. Check PARCEL_PUBLIC_URL, PARCEL_CONTENT_URL and PARCEL_ALLOWED_HOSTS."))
		return
	}
	ip := reqctx.From(r.Context()).ClientIP
	if wait, ok := s.general.Allow(ratelimit.ClientKey(ip), time.Now()); !ok {
		s.fail(w, r, tooManyRequests(w, wait))
		return
	}
	onContentHost := s.cfg.ContentIsolated() && host == s.cfg.ContentURL.Host
	isShare := strings.HasPrefix(r.URL.Path, shares.PathPrefix)
	isContent := isShare || strings.HasPrefix(r.URL.Path, contentPrefix)
	switch {
	case onContentHost && r.URL.Path == webapp.PreviewSessionPath:
		s.startPreviewSession(w, r)
	case isShare && (onContentHost || !s.cfg.ContentIsolated()):
		s.sharePages.ServeHTTP(w, r)
	case isContent && (onContentHost || !s.cfg.ContentIsolated()):
		s.serveContentRoute(w, r)
	case isContent:
		s.fail(w, r, problem.NotFound("page"))
	case onContentHost:
		secureAPIResponse(w.Header())
		s.sharePages.ServeHTTP(w, r)
	default:
		secureAPIResponse(w.Header())
		s.mux.ServeHTTP(w, r)
	}
}

func secureAPIResponse(h http.Header) {
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.Ready(ctx); err != nil {
		s.log.WarnContext(ctx, "not ready", "error", err)
		transport.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	transport.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) observe(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		info := reqctx.Info{RequestID: strings.ToLower(rand.Text()), ClientIP: s.clientIP(r), UserAgent: truncate(r.UserAgent(), 512)}
		r = r.WithContext(reqctx.With(r.Context(), info))
		w.Header().Set("X-Request-Id", info.RequestID)
		recorder := &transport.Recorder{ResponseWriter: w}
		defer func() {
			cause := recover()
			aborted, _ := cause.(error)
			if cause != nil && !errors.Is(aborted, http.ErrAbortHandler) {
				s.log.ErrorContext(r.Context(), "handler panicked", "request_id", info.RequestID, "panic", fmt.Sprint(cause), "stack", string(debug.Stack()))
				if recorder.Status == 0 {
					s.fail(recorder, r, errors.New("panic"))
				}
			}
			s.finish(r, recorder, info, start)
			if r.ContentLength != 0 {
				_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(unreadBody))
			}
			if cause != nil && recorder.Bytes > 0 {
				panic(http.ErrAbortHandler)
			}
		}()
		next(recorder, r)
	})
}

func (s *Server) finish(r *http.Request, recorder *transport.Recorder, info reqctx.Info, start time.Time) {
	pattern := r.Pattern
	switch {
	case strings.HasPrefix(pattern, s3api.PatternPrefix):
	case strings.HasPrefix(r.URL.Path, contentPrefix):
		pattern = r.Method + " " + contentPrefix + "{bucket}/{key}"
	case pattern == "" && slices.Contains([]string{"/healthz", "/readyz", webapp.PreviewSessionPath}, r.URL.Path):
		pattern = r.Method + " " + r.URL.Path
	case pattern == "":
		pattern = "unmatched"
	}
	if recorder.Status == 0 {
		recorder.Status = http.StatusOK
	}
	method := r.Method
	if !slices.Contains([]string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}, method) {
		method = "other"
	}
	elapsed := time.Since(start)
	s.requests.WithLabelValues(method, pattern, strconv.Itoa(recorder.Status)).Observe(elapsed.Seconds())
	_, path, _ := strings.Cut(pattern, " ")
	span := trace.SpanFromContext(r.Context())
	span.SetName(pattern)
	span.SetAttributes(attribute.String("url.path", path), attribute.String("url.query", ""))
	level := slog.LevelInfo
	if strings.HasSuffix(pattern, "/healthz") || strings.HasSuffix(pattern, "/readyz") {
		level = slog.LevelDebug
	}
	s.log.Log(r.Context(), level, "request",
		"request_id", info.RequestID, "method", r.Method, "route", pattern, "status", recorder.Status,
		"bytes", recorder.Bytes, "duration_ms", elapsed.Milliseconds(), "client_ip", info.ClientIP.String())
}

func (s *Server) clientIP(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	ip = ip.Unmap()
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for _, hop := range slices.Backward(forwarded) {
		if !s.trusted(ip) {
			break
		}
		next, err := netip.ParseAddr(strings.TrimSpace(hop))
		if err != nil {
			break
		}
		ip = next.Unmap()
	}
	return ip
}

func (s *Server) trusted(ip netip.Addr) bool {
	return slices.ContainsFunc(s.cfg.TrustedProxies, func(p netip.Prefix) bool { return p.Contains(ip) })
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	transport.WriteProblem(w, r, s.log.With("request_id", reqctx.From(r.Context()).RequestID), err)
}

func tooManyRequests(w http.ResponseWriter, wait time.Duration) error {
	w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
	return problem.New(http.StatusTooManyRequests, "rate_limited", "Too many requests. Wait and try again.")
}

func truncate(value string, most int) string {
	if len(value) > most {
		value = value[:most]
	}
	return strings.ToValidUTF8(strings.ReplaceAll(value, "\x00", ""), "")
}
