package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/rs/cors"
)

type config struct {
	Port           int            `json:"port"`
	Backend        string         `json:"backend"`
	BackendOptions map[string]any `json:"backend_options"`
	CorsOrigins    []string       `json:"cors_origins"`
}

func loadConfig() (*config, error) {
	if len(os.Args) < 2 {
		return nil, fmt.Errorf("specify config file")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		return nil, err
	}
	cfg := &config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.Port == 0 {
		cfg.Port = 8765
	}
	if cfg.BackendOptions == nil {
		cfg.BackendOptions = map[string]any{}
	}
	return cfg, nil
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	factory, ok := registry[cfg.Backend]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown backend: %s\n", cfg.Backend)
		os.Exit(1)
	}
	backend, err := factory(cfg.BackendOptions)
	if err != nil {
		fmt.Fprintf(os.Stderr, "backend init failed: %v\n", err)
		os.Exit(1)
	}

	handler := newHandler(cfg, backend)

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	log.Printf("scan-gateway listening on %s (backend=%s)", addr, cfg.Backend)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

func newHandler(cfg *config, backend Backend) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"backend": cfg.Backend,
		})
	})

	mux.HandleFunc("POST /scan", func(w http.ResponseWriter, r *http.Request) {
		pdf, err := backend.Scan()
		if err != nil {
			http.Error(w, fmt.Sprintf("scan failed: %v", err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Write(pdf)
	})

	options := cors.Options{
		AllowedOrigins: cfg.CorsOrigins,
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
	}
	// rs/cors treats an empty list as "allow every origin".
	if len(cfg.CorsOrigins) == 0 {
		options.AllowOriginFunc = func(string) bool { return false }
	}
	c := cors.New(options)
	next := c.Handler(mux)

	// CORS headers only stop a page from reading the response, so reject
	// unlisted origins before the scanner runs. Non-browser clients send no Origin.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" && !c.OriginAllowed(r) {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
