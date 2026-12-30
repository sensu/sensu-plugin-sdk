package httpclient_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	corev2 "github.com/sensu/core/v2"
	"github.com/sensu/sensu-plugin-sdk/httpclient"
)

func TestClientGet(t *testing.T) {
	config := httpclient.CoreClientConfig{
		URL:    server.URL,
		APIKey: "use transport layer security",
		CACert: server.Certificate(),
	}
	cl := httpclient.NewCoreClient(config)
	req := httpclient.NewEventRequest("default", "server", "network")
	event := new(corev2.Event)
	_, err := cl.GetResource(context.Background(), req, event)
	if err != nil {
		t.Fatal(err)
	}
	if event.Timestamp == 0 {
		t.Fatal("0 timestamp")
	}
}

func TestClientPut(t *testing.T) {
	config := httpclient.CoreClientConfig{
		URL:    server.URL,
		APIKey: "use transport layer security",
		CACert: server.Certificate(),
	}
	cl := httpclient.NewCoreClient(config)
	check := corev2.FixtureCheckConfig("fake")
	req := httpclient.ResourceRequest{Resource: check}
	_, err := cl.PutResource(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
}

func TestClientPost(t *testing.T) {
	config := httpclient.CoreClientConfig{
		URL:    server.URL,
		APIKey: "use transport layer security",
		CACert: server.Certificate(),
	}
	cl := httpclient.NewCoreClient(config)
	check := corev2.FixtureCheckConfig("fake")
	req := httpclient.ResourceRequest{Resource: check}
	_, err := cl.PostResource(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
}

func TestClientDelete(t *testing.T) {
	config := httpclient.CoreClientConfig{
		URL:    server.URL,
		APIKey: "use transport layer security",
		CACert: server.Certificate(),
	}
	cl := httpclient.NewCoreClient(config)
	check := corev2.FixtureCheckConfig("fake")
	req := httpclient.ResourceRequest{Resource: check}
	_, err := cl.DeleteResource(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
}

func TestClientPostPath(t *testing.T) {
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		path = r.URL.EscapedPath()
	}))
	defer server.Close()
	cl := httpclient.NewCoreClient(httpclient.CoreClientConfig{URL: server.URL})

	check := corev2.FixtureCheckConfig("fake")
	escaped, err := httpclient.NewResourceRequest("core/v2", "CheckConfig", "default", "a b/c")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		resource corev2.Resource
		want     string
	}{
		{"namespaced", check, "/api/core/v2/namespaces/default/checks"},
		{"escaped name", escaped.Resource, "/api/core/v2/namespaces/default/checks"},
		{"cluster wide", &corev2.ClusterRole{ObjectMeta: corev2.ObjectMeta{Name: "admin"}}, "/api/core/v2/clusterroles"},
		{"namespace", &corev2.Namespace{Name: "dev"}, "/api/core/v2/namespaces"},
		{"user", &corev2.User{Username: "bob"}, "/api/core/v2/users"},
		{"empty name", &corev2.CheckConfig{ObjectMeta: corev2.ObjectMeta{Namespace: "default"}}, "/api/core/v2/namespaces/default/checks"},
		{"event", httpclient.NewEventRequest("default", "server", "network").Resource, "/api/core/v2/namespaces/default/events/server/network"},
	}
	for _, test := range tests {
		path = ""
		if _, err := cl.PostResource(context.Background(), httpclient.ResourceRequest{Resource: test.resource}); err != nil {
			t.Fatal(err)
		}
		if path != test.want {
			t.Errorf("%s: got %s, want %s", test.name, path, test.want)
		}
	}
	if check.Name != "fake" {
		t.Errorf("resource mutated: %q", check.Name)
	}
}

func TestClientTransportKeepsDefaults(t *testing.T) {
	for name, config := range map[string]httpclient.CoreClientConfig{
		"ca cert":     {CACert: server.Certificate()},
		"skip verify": {InsecureSkipVerify: true},
	} {
		transport := httpclient.NewCoreClient(config).HTTPClient.Transport.(*http.Transport)
		if transport == http.DefaultTransport {
			t.Errorf("%s: default transport not cloned", name)
		}
		if transport.Proxy == nil || transport.TLSHandshakeTimeout == 0 {
			t.Errorf("%s: proxy or timeouts missing", name)
		}
	}
	if c := http.DefaultTransport.(*http.Transport).TLSClientConfig; c != nil && (c.RootCAs != nil || c.InsecureSkipVerify) {
		t.Error("default transport modified")
	}
}

type roundTripper struct{ http.RoundTripper }

func TestClientTransportCustomDefault(t *testing.T) {
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = roundTripper{original}

	cl := httpclient.NewCoreClient(httpclient.CoreClientConfig{InsecureSkipVerify: true})
	if !cl.HTTPClient.Transport.(*http.Transport).TLSClientConfig.InsecureSkipVerify {
		t.Fatal("skip verify not set")
	}
}
