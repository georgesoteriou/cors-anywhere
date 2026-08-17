package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"

func main() {
	mux := http.NewServeMux()

	// 1. Dedicated health check route
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// 2. Main Proxy Handler
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Instantly handle preflight OPTIONS requests without proxying
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.Header().Set("Access-Control-Expose-Headers", "*")
			w.WriteHeader(http.StatusOK)
			return
		}

		// Extract target URL from raw query string
		targetStr := r.URL.RawQuery
		if targetStr == "" {
			http.Error(w, "Missing target URL. Usage: /?https://example.com", http.StatusBadRequest)
			return
		}

		if strings.HasPrefix(targetStr, "http%3A") || strings.HasPrefix(targetStr, "https%3A") {
			if unescaped, err := url.QueryUnescape(targetStr); err == nil {
				targetStr = unescaped
			}
		}

		targetURL, err := url.Parse(targetStr)
		if err != nil || targetURL.Scheme == "" || targetURL.Host == "" {
			http.Error(w, "Invalid target URL", http.StatusBadRequest)
			return
		}

		// Configure Reverse Proxy
		proxy := &httputil.ReverseProxy{
			Director: func(req *http.Request) {
				req.URL = targetURL
				req.Host = targetURL.Host 

				req.Header.Del("Origin")
				req.Header.Del("Referer")

				ua := req.Header.Get("User-Agent")
				if ua == "" || strings.Contains(ua, "Go-http-client") {
					req.Header.Set("User-Agent", defaultUserAgent)
				}
			},
			ModifyResponse: func(resp *http.Response) error {
				// We ONLY set the header here for the proxy path. 
				// Go will copy this to the final response exactly once.
				resp.Header.Set("Access-Control-Allow-Origin", "*")
				resp.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				resp.Header.Set("Access-Control-Allow-Headers", "*")
				return nil
			},
		}

		proxy.ServeHTTP(w, r)
	})

	// 3. Server Configuration
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Custom Go CORS proxy listening on :8080...")
	log.Fatal(server.ListenAndServe())
}
