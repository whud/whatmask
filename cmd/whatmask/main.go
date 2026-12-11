// SPDX-License-Identifier: GPL-3.0-or-later

// Command whatmask is a subnet calculator with a command-line mode and a
// web server mode (--serve).
//
// Based on whatmask by Joe Laffey (laffeycomputer.com/whatmask.html) and
// its Ruby rewrite by Mike Gee (github.com/geezyx/whatmask).
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/whud/whatmask/internal/whatmask"
)

//go:embed static
var staticFiles embed.FS

// version can be set at build time with -ldflags "-X main.version=v1.2.3".
// Otherwise it is taken from the module version recorded by go install.
var version = ""

func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func main() {
	serve := flag.Bool("serve", false, "start web server instead of CLI mode")
	port := flag.String("port", "", "port for web server (default: 8080, or PORT env)")
	trustCloudflare := flag.Bool("trust-cloudflare", false,
		"use the Cf-Connecting-Ip header as the client address for rate limiting;\n"+
			"only set this when all traffic comes through Cloudflare")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: whatmask [options] [input]\n\n")
		fmt.Fprintf(os.Stderr, "Subnet calculator. Pass an input for CLI mode, or --serve for web server.\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  whatmask /24                    Mask lookup\n")
		fmt.Fprintf(os.Stderr, "  whatmask 192.168.1.0/24         Network calculation\n")
		fmt.Fprintf(os.Stderr, "  whatmask 255.255.255.0          Mask from dotted quad\n")
		fmt.Fprintf(os.Stderr, "  whatmask 0xffffff00             Mask from hex\n")
		fmt.Fprintf(os.Stderr, "  whatmask 2001:db8::/32          IPv6 network\n")
		fmt.Fprintf(os.Stderr, "  whatmask --serve                Start web server\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("whatmask", versionString())
		return
	}

	if *serve {
		startServer(*port, *trustCloudflare)
		return
	}

	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	input := strings.Join(flag.Args(), "")
	result, err := whatmask.ParseInput(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	printResult(result)
}

func printResult(result whatmask.Result) {
	switch v := result.(type) {
	case *whatmask.MaskResult:
		fmt.Printf("CIDR:             /%d\n", v.CIDR)
		fmt.Printf("Netmask:          %s\n", v.Netmask)
		fmt.Printf("Hex:              %s\n", v.Hex)
		fmt.Printf("Wildcard:         %s\n", v.Wildcard)
		fmt.Printf("Usable hosts:     %d\n", v.Usable)
	case *whatmask.NetworkResult:
		fmt.Printf("Address:          %s\n", v.Address)
		fmt.Printf("CIDR:             /%d\n", v.CIDR)
		fmt.Printf("Netmask:          %s\n", v.Netmask)
		fmt.Printf("Hex:              %s\n", v.Hex)
		fmt.Printf("Wildcard:         %s\n", v.Wildcard)
		fmt.Printf("Network:          %s\n", v.Network)
		fmt.Printf("Broadcast:        %s\n", v.Broadcast)
		fmt.Printf("First usable:     %s\n", v.First)
		fmt.Printf("Last usable:      %s\n", v.Last)
		fmt.Printf("Usable hosts:     %d\n", v.Usable)
	case *whatmask.IPv6Result:
		fmt.Printf("Address:          %s\n", v.Address)
		fmt.Printf("Address (full):   %s\n", v.AddressFull)
		fmt.Printf("CIDR:             /%d\n", v.CIDR)
		fmt.Printf("Network:          %s\n", v.Network)
		fmt.Printf("Network (full):   %s\n", v.NetworkFull)
		fmt.Printf("Last address:     %s\n", v.Last)
		fmt.Printf("Last (full):      %s\n", v.LastFull)
		fmt.Printf("Total addresses:  %s\n", v.Total)
		fmt.Printf("Type:             %s\n", v.Type)
	}
}

func startServer(portFlag string, trustCloudflare bool) {
	p := portFlag
	if p == "" {
		p = os.Getenv("PORT")
	}
	if p == "" {
		p = "8080"
	}

	mux := http.NewServeMux()

	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(staticFS)))
	mux.HandleFunc("/api/calc", handleCalc)
	mux.HandleFunc("/api/version", handleVersion)

	limiter := newRateLimiter(trustCloudflare)
	go limiter.cleanupLoop()
	handler := securityHeaders(limiter.middleware(mux))

	srv := &http.Server{
		Addr:              ":" + p,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	if trustCloudflare {
		log.Printf("rate limiting by Cf-Connecting-Ip header (--trust-cloudflare)")
	}
	log.Printf("whatmask listening on :%s", p)
	log.Fatal(srv.ListenAndServe())
}

func handleCalc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	input := r.URL.Query().Get("input")
	if input == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid input"})
		return
	}

	result, err := whatmask.ParseInput(input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid input"})
		return
	}

	// Each response is the result's fields plus a "mode" field naming its type.
	switch v := result.(type) {
	case *whatmask.MaskResult:
		writeJSON(w, http.StatusOK, struct {
			Mode string `json:"mode"`
			*whatmask.MaskResult
		}{v.Mode(), v})
	case *whatmask.NetworkResult:
		writeJSON(w, http.StatusOK, struct {
			Mode string `json:"mode"`
			*whatmask.NetworkResult
		}{v.Mode(), v})
	case *whatmask.IPv6Result:
		writeJSON(w, http.StatusOK, struct {
			Mode string `json:"mode"`
			*whatmask.IPv6Result
		}{v.Mode(), v})
	}
}

// handleVersion reports the running version, shown in the web UI footer.
func handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"version": versionString()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		next.ServeHTTP(w, r)
	})
}

// Rate limiting: each client may make rateLimit requests per rateWindow.
const (
	rateLimit   = 60
	rateWindow  = time.Minute
	maxVisitors = 10000 // cap on tracked clients, so memory use stays bounded
)

type visitor struct {
	count   int
	resetAt time.Time
}

type rateLimiter struct {
	trustCloudflare bool

	mu       sync.Mutex
	visitors map[string]*visitor
}

func newRateLimiter(trustCloudflare bool) *rateLimiter {
	return &rateLimiter{
		trustCloudflare: trustCloudflare,
		visitors:        make(map[string]*visitor),
	}
}

// clientIP returns the address used to identify a client. By default this is
// the connection's address. With trustCloudflare, it is the Cf-Connecting-Ip
// header that Cloudflare sets; anyone can send that header, so it is only
// trusted when the server is reachable through Cloudflare alone.
func (l *rateLimiter) clientIP(r *http.Request) string {
	if l.trustCloudflare {
		if ip := r.Header.Get("Cf-Connecting-Ip"); net.ParseIP(ip) != nil {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// allow records a request from ip and reports whether it is within the limit.
func (l *rateLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	v, ok := l.visitors[ip]
	if ok && now.Before(v.resetAt) {
		v.count++
		return v.count <= rateLimit
	}
	if !ok && len(l.visitors) >= maxVisitors {
		l.removeExpired(now)
		if len(l.visitors) >= maxVisitors {
			// The table is full of active clients. Let the request through
			// untracked rather than refusing every new visitor.
			return true
		}
	}
	l.visitors[ip] = &visitor{count: 1, resetAt: now.Add(rateWindow)}
	return true
}

// removeExpired forgets clients whose window has ended. Callers hold l.mu.
func (l *rateLimiter) removeExpired(now time.Time) {
	for ip, v := range l.visitors {
		if !now.Before(v.resetAt) {
			delete(l.visitors, ip)
		}
	}
}

func (l *rateLimiter) cleanupLoop() {
	for range time.Tick(5 * time.Minute) {
		l.mu.Lock()
		l.removeExpired(time.Now())
		l.mu.Unlock()
	}
}

func (l *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(l.clientIP(r), time.Now()) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests, try again in a minute"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
