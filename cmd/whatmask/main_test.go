package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandleVersion(t *testing.T) {
	old := version
	version = "v1.2.3"
	defer func() { version = old }()

	rec := httptest.NewRecorder()
	handleVersion(rec, httptest.NewRequest(http.MethodGet, "/api/version", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["version"] != "v1.2.3" {
		t.Errorf("version = %q, want v1.2.3", got["version"])
	}
}

func TestHandleVersionRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handleVersion(rec, httptest.NewRequest(http.MethodPost, "/api/version", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func requestFrom(remoteAddr, cfIP string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remoteAddr
	if cfIP != "" {
		r.Header.Set("Cf-Connecting-Ip", cfIP)
	}
	return r
}

func TestClientIPIgnoresCloudflareHeaderByDefault(t *testing.T) {
	l := newRateLimiter(false)
	got := l.clientIP(requestFrom("203.0.113.7:5555", "198.51.100.1"))
	if got != "203.0.113.7" {
		t.Errorf("clientIP = %q, want the connection address 203.0.113.7", got)
	}
}

func TestClientIPUsesCloudflareHeaderWhenTrusted(t *testing.T) {
	l := newRateLimiter(true)
	if got := l.clientIP(requestFrom("172.17.0.1:5555", "198.51.100.1")); got != "198.51.100.1" {
		t.Errorf("clientIP = %q, want header address 198.51.100.1", got)
	}
	// A header that is not an IP address is ignored.
	if got := l.clientIP(requestFrom("172.17.0.1:5555", "not-an-ip")); got != "172.17.0.1" {
		t.Errorf("clientIP = %q, want connection address 172.17.0.1", got)
	}
}

func TestRateLimitPerClient(t *testing.T) {
	l := newRateLimiter(false)
	now := time.Now()
	for i := 1; i <= rateLimit; i++ {
		if !l.allow("192.0.2.1", now) {
			t.Fatalf("request %d refused, want allowed", i)
		}
	}
	if l.allow("192.0.2.1", now) {
		t.Fatal("request over the limit allowed, want refused")
	}
	if !l.allow("192.0.2.2", now) {
		t.Fatal("other client refused, want allowed")
	}
	if !l.allow("192.0.2.1", now.Add(rateWindow)) {
		t.Fatal("request after the window refused, want allowed")
	}
}

func TestFullTableDoesNotLockOutNewClients(t *testing.T) {
	l := newRateLimiter(false)
	now := time.Now()
	for i := 0; i < maxVisitors; i++ {
		l.allow(fmt.Sprintf("10.%d.%d.%d", i>>16&255, i>>8&255, i&255), now)
	}
	if !l.allow("192.0.2.99", now) {
		t.Fatal("new client refused while table is full, want allowed")
	}
	if len(l.visitors) > maxVisitors {
		t.Fatalf("tracking %d clients, want at most %d", len(l.visitors), maxVisitors)
	}
	// Once the old entries expire, new clients are tracked again.
	later := now.Add(rateWindow)
	l.allow("192.0.2.100", later)
	if _, ok := l.visitors["192.0.2.100"]; !ok {
		t.Fatal("new client not tracked after old entries expired")
	}
}

func TestRateLimitResponseIsJSON(t *testing.T) {
	l := newRateLimiter(false)
	h := l.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	var rec *httptest.ResponseRecorder
	for i := 0; i <= rateLimit; i++ {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, requestFrom("192.0.2.1:1", ""))
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || got["error"] == "" {
		t.Errorf("body is not a JSON error: %v %v", got, err)
	}
}
