package main

import (
	"io"
	"net/http"
	"net/url"
	"time"
)

const maxProxyRequestBodyBytes = 1 << 20
const proxyRequestTimeout = 10 * time.Second
const proxyClientTokenHeader = "X-MyUrls-Proxy-Token"

func ShortProxyHandler(upstreamURL string, token string, clientToken string) http.HandlerFunc {
	client := &http.Client{Timeout: proxyRequestTimeout}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if token == "" {
			http.Error(w, "proxy token is not configured", http.StatusInternalServerError)
			return
		}
		if clientToken == "" {
			http.Error(w, "proxy client token is not configured", http.StatusInternalServerError)
			return
		}
		if !constantTimeTokenEqual(clientToken, r.Header.Get(proxyClientTokenHeader)) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxProxyRequestBodyBytes)
		upstreamRequest, err := http.NewRequestWithContext(r.Context(), http.MethodPost, upstreamURL, r.Body)
		if err != nil {
			http.Error(w, "failed to create upstream request", http.StatusInternalServerError)
			return
		}

		upstreamRequest.Header.Set("Authorization", "Bearer "+token)
		if contentType := r.Header.Get("Content-Type"); contentType != "" {
			upstreamRequest.Header.Set("Content-Type", contentType)
		}

		upstreamResponse, err := client.Do(upstreamRequest)
		if err != nil {
			http.Error(w, "failed to call upstream shortener", http.StatusBadGateway)
			return
		}
		defer upstreamResponse.Body.Close()

		if contentType := upstreamResponse.Header.Get("Content-Type"); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(upstreamResponse.StatusCode)
		if _, err := io.Copy(w, upstreamResponse.Body); err != nil {
			logger.Warn("failed to copy upstream response: ", err.Error())
		}
	}
}

func runProxy() {
	if err := validateProxyUpstreamURL(proxyUpstreamURL); err != nil {
		logger.Fatalln("invalid proxy upstream URL: ", err)
	}
	handler := ShortProxyHandler(proxyUpstreamURL, createToken, proxyClientToken)
	server := &http.Server{
		Addr:              proxyBind + ":" + proxyPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	logger.Infof("proxy running on %s:%s", proxyBind, proxyPort)
	if err := server.ListenAndServe(); err != nil {
		logger.Fatalln("proxy server failed: ", err)
	}
}

func validateProxyUpstreamURL(value string) error {
	parsedURL, err := url.Parse(value)
	if err != nil {
		return err
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return url.InvalidHostError("upstream scheme must be http or https")
	}
	if parsedURL.Host == "" {
		return url.InvalidHostError("upstream host is required")
	}
	if parsedURL.User != nil {
		return url.InvalidHostError("upstream credentials are not allowed")
	}
	if !isAllowedProxyUpstreamHost(parsedURL.Host) {
		return url.InvalidHostError("upstream host must be an allowed internal host")
	}
	if parsedURL.Path != "/short" {
		return url.InvalidHostError("upstream path must be /short")
	}
	return nil
}

func isAllowedProxyUpstreamHost(host string) bool {
	switch host {
	case "myurls:8080", "localhost:8080", "127.0.0.1:8080":
		return true
	default:
		return false
	}
}
