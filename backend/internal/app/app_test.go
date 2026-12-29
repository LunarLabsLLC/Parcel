package app_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/app"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/logging"
)

func get(t *testing.T, url, host string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

func TestRunServesObservesAndStops(t *testing.T) {
	traces := make(chan string, 16)
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		traces <- r.URL.Path + " " + string(body)
	}))
	defer collector.Close()
	env := map[string]string{
		"PARCEL_HTTP_ADDR":    "127.0.0.1:0",
		"PARCEL_METRICS_ADDR": "127.0.0.1:0",
		"PARCEL_DATABASE_URL": databasetest.New(t).Config().ConnString(),
		"PARCEL_SECRET_KEY":   strings.Repeat("k", 32),
		"PARCEL_STORAGE_PATH": t.TempDir(),
		"PARCEL_REGISTRATION": "open",
	}
	cfg, err := config.Load(func(name string) (string, bool) { v, ok := env[name]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	logs, writer := io.Pipe()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	stopped := make(chan error, 1)
	go func() {
		stopped <- app.Run(ctx, cfg, logging.New(writer, cfg.LogLevel, cfg.LogFormat), "1.2.3-test")
		writer.Close()
	}()
	addresses := map[string]string{}
	announced, warned := "", false
	lines := bufio.NewScanner(logs)
	for len(addresses) < 2 && lines.Scan() {
		var line struct {
			Msg, Server, Addr string
			SetupToken        string `json:"setup_token"`
		}
		if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		announced += line.SetupToken
		warned = warned || strings.Contains(line.Msg, "registration stays closed") && strings.Contains(line.Msg, "PARCEL_ORGANIZATION_QUOTA_BYTES and PARCEL_ORGANIZATION_QUOTA_OBJECTS")
		if line.Msg == "listening" {
			addresses[line.Server] = "http://" + line.Addr
		}
	}
	if len(addresses) < 2 {
		t.Fatalf("server did not start: %v", <-stopped)
	}
	go func() { _, _ = io.Copy(io.Discard, logs) }()
	if len(announced) < 20 {
		t.Errorf("no setup token was announced for an empty instance")
	}
	if !warned {
		t.Error("nothing says that registration stays closed without limits")
	}
	if status, body := get(t, addresses["api"]+"/readyz", ""); status != http.StatusOK {
		t.Errorf("readyz = %d %s", status, body)
	}
	if status, body := get(t, addresses["api"]+"/api/v1/auth/config", "localhost:8080"); status != http.StatusOK || !strings.Contains(body, `"registration":"setup"`) {
		t.Errorf("API = %d %s", status, body)
	}
	if status, _ := get(t, addresses["api"]+"/metrics", "localhost:8080"); status != http.StatusNotFound {
		t.Errorf("the public listener serves metrics: %d", status)
	}
	if status, _ := get(t, addresses["api"]+"/c/00000000-0000-4000-8000-000000000000/payroll.pdf?expires=1&signature=live-signature", "localhost:8080"); status != http.StatusForbidden {
		t.Errorf("forged link = %d", status)
	}
	_, metrics := get(t, addresses["metrics"]+"/metrics", "")
	for _, want := range []string{
		`parcel_build_info{version="1.2.3-test"} 1`,
		`parcel_http_request_duration_seconds_count{method="GET",route="GET /api/v1/auth/config",status="200"} 1`,
		`parcel_storage_operation_duration_seconds_count{driver="filesystem",operation="check",outcome="ok"}`,
		`parcel_database_connections{state="max"} 20`,
	} {
		if !strings.Contains(metrics, want) {
			t.Errorf("metrics do not contain %s", want)
		}
	}
	stop()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("shutdown: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("server did not stop")
	}
	exported := ""
	for len(traces) > 0 {
		exported += <-traces
	}
	for _, want := range []string{"/v1/traces ", "parcel-server", "storage.check", "/c/{bucket}/{key}"} {
		if !strings.Contains(exported, want) {
			t.Errorf("%d bytes of traces do not contain %s", len(exported), want)
		}
	}
	for _, private := range []string{"live-signature", "payroll"} {
		if strings.Contains(exported, private) {
			t.Errorf("traces contain %s", private)
		}
	}
}
