package sensu_test

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/sensu/sensu-plugin-sdk/sensu"
)

func TestSecurityConfig(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	tf, err := ioutil.TempFile("", "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		os.Remove(tf.Name())
	}()
	if _, err := tf.Write(server.Certificate().Raw); err != nil {
		t.Fatal(err)
	}
	if err := tf.Close(); err != nil {
		t.Fatal(err)
	}
	cfg := sensu.SecurityConfig{
		CACertificate: tf.Name(),
	}
	cert, err := cfg.GetCACertificate()
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{}
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(cert)
	client.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs: rootCAs,
		},
	}
	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(req); err != nil {
		t.Fatal(err)
	}
}

func TestSecurityConfig_PEM(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()

	// non-certificate blocks are skipped, the first certificate wins
	data := pem.EncodeToMemory(&pem.Block{Type: "EC PARAMETERS", Bytes: []byte("x")})
	data = append(data, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})...)
	data = append(data, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("x")})...)

	file := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	cfg := sensu.SecurityConfig{CACertificate: file}
	cert, err := cfg.GetCACertificate()
	if err != nil {
		t.Fatal(err)
	}
	if !cert.Equal(server.Certificate()) {
		t.Fatal("wrong certificate")
	}
}
