package api

import (
	"testing"

	"mihomoTui/internal/testapi"
)

func TestNewMaintenanceEndpoints(t *testing.T) {
	srv, rec := testapi.NewMockMihomoServerWithRecorder()
	defer srv.Close()

	c := NewClient(srv.URL, "secret")

	if err := c.CloseAllConnections(); err != nil {
		t.Fatalf("CloseAllConnections failed: %v", err)
	}
	if err := c.FlushFakeIPCache(); err != nil {
		t.Fatalf("FlushFakeIPCache failed: %v", err)
	}
	if err := c.FlushDNSCache(); err != nil {
		t.Fatalf("FlushDNSCache failed: %v", err)
	}
	if err := c.RestartCore(); err != nil {
		t.Fatalf("RestartCore failed: %v", err)
	}
	if err := c.RefreshProxyProvider("default"); err != nil {
		t.Fatalf("RefreshProxyProvider failed: %v", err)
	}
	if err := c.HealthCheckProxyProvider("default"); err != nil {
		t.Fatalf("HealthCheckProxyProvider failed: %v", err)
	}
	dnsResp, err := c.QueryDNS("example.com", "A")
	if err != nil {
		t.Fatalf("QueryDNS failed: %v", err)
	}
	if len(dnsResp.Answer) != 1 || dnsResp.Answer[0].Data != "93.184.216.34" {
		t.Fatalf("unexpected DNS response: %+v", dnsResp)
	}

	reqs := rec.Requests()
	assertRequest(t, reqs, "DELETE", "/connections")
	assertRequest(t, reqs, "POST", "/cache/fakeip/flush")
	assertRequest(t, reqs, "POST", "/cache/dns/flush")
	assertRequest(t, reqs, "POST", "/restart")
	assertRequest(t, reqs, "PUT", "/providers/proxies/default")
	assertRequest(t, reqs, "GET", "/providers/proxies/default/healthcheck")
	assertRequest(t, reqs, "GET", "/dns/query")
}
