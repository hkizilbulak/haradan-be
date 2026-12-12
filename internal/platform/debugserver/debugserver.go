// Package debugserver optionally exposes net/http/pprof on a loopback-only
// address so memory and CPU profiles can be taken from inside the container
// (e.g. `curl -o heap.out http://127.0.0.1:6060/debug/pprof/heap`).
package debugserver

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"strings"
	"time"
)

// StartFromEnv starts the pprof server when envVar (e.g. PPROF_ADDR) is set.
// Non-loopback hosts are refused so profiles are never exposed publicly.
func StartFromEnv(envVar string, log *slog.Logger) {
	addr := strings.TrimSpace(os.Getenv(envVar))
	if addr == "" {
		return
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		log.Warn("pprof disabled: invalid address", "env", envVar, "error", err)
		return
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		log.Warn("pprof disabled: address must be loopback", "env", envVar, "addr", addr)
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Info("pprof server starting", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Warn("pprof server stopped", "error", err)
		}
	}()
}
