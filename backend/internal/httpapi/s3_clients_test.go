package httpapi_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func TestS3Clients(t *testing.T) {
	t.Parallel()
	image := os.Getenv("PARCEL_TEST_S3_CLIENTS_IMAGE")
	if image == "" {
		t.Skip("PARCEL_TEST_S3_CLIENTS_IMAGE is not set")
	}
	for _, scheme := range []string{"http", "https"} {
		listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		_, port, _ := net.SplitHostPort(listener.Addr().String())
		endpoint := scheme + "://s3.test:" + port
		in := start(t, "PARCEL_S3_API_URL="+endpoint)
		in.firstAccount()
		key := in.tenant("alice").s3(authz.S3Scopes, nil, nil)
		server := httptest.NewUnstartedServer(in.app.API.Handler())
		_ = server.Listener.Close()
		server.Listener = listener
		args := []string{
			"run", "--rm", "--network", "host", "--add-host", "s3.test:127.0.0.1", "--add-host", "files.s3.test:127.0.0.1",
			"--env", "ENDPOINT=" + endpoint, "--env", "AWS_ACCESS_KEY_ID=" + key.accessKey, "--env", "AWS_SECRET_ACCESS_KEY=" + key.secret,
		}
		if scheme == "http" {
			server.Start()
		} else {
			certificate, file := selfSigned(t, "s3.test", "*.s3.test")
			server.TLS = &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12}
			server.StartTLS()
			args = append(args, "--volume", file+":/ca.pem:ro", "--env", "AWS_CA_BUNDLE=/ca.pem", "--env", "NODE_EXTRA_CA_CERTS=/ca.pem", "--env", "CURL_CA_BUNDLE=/ca.pem")
		}
		t.Cleanup(server.Close)
		for _, client := range []string{"aws", "aws-copy", "rclone", "restic", "mc", "s3cmd", "sdk"} {
			t.Run(scheme+"/"+client, func(t *testing.T) {
				t.Parallel()
				run := exec.CommandContext(t.Context(), "docker", slices.Concat(args, []string{image, "sh", "/clients/" + client + ".sh"})...)
				if output, err := run.CombinedOutput(); err != nil {
					t.Errorf("%v\n%s", err, output)
				} else {
					t.Logf("%s", output)
				}
			})
		}
	}
}

func selfSigned(t *testing.T, names ...string) (certificate tls.Certificate, file string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: names[0]}, DNSNames: names, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	file = filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, file
}
