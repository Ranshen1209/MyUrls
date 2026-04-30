package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShortProxyForwardsFormWithBearerToken(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		assert.Contains(t, r.Header.Get("Content-Type"), "application/x-www-form-urlencoded")
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "encoded-url", r.Form.Get("longUrl"))
		assert.Equal(t, "custom", r.Form.Get("shortKey"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"Code":1,"ShortUrl":"https://suburl.sakrylle.com/abc1234"}`)
	}))
	defer upstream.Close()

	form := url.Values{}
	form.Set("longUrl", "encoded-url")
	form.Set("shortKey", "custom")
	request := httptest.NewRequest(http.MethodPost, "/api/short", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set(proxyClientTokenHeader, "proxy-secret")
	recorder := httptest.NewRecorder()

	ShortProxyHandler(upstream.URL+"/short", "secret", "proxy-secret").ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"Code":1,"ShortUrl":"https://suburl.sakrylle.com/abc1234"}`, recorder.Body.String())
}

func TestShortProxyRejectsMissingToken(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/short", strings.NewReader("longUrl=encoded-url"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	ShortProxyHandler("http://example.invalid/short", "", "proxy-secret").ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "proxy token is not configured")
}

func TestShortProxyRejectsNonPostMethods(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/short", nil)
	recorder := httptest.NewRecorder()

	ShortProxyHandler("http://example.invalid/short", "secret", "proxy-secret").ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusMethodNotAllowed, recorder.Code)
}

func TestShortProxyRejectsMissingClientToken(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/short", strings.NewReader("longUrl=encoded-url"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	ShortProxyHandler("http://example.invalid/short", "secret", "proxy-secret").ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "unauthorized")
}

func TestShortProxyRejectsMissingConfiguredClientToken(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/short", strings.NewReader("longUrl=encoded-url"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	ShortProxyHandler("http://example.invalid/short", "secret", "").ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "proxy client token is not configured")
}

func TestValidateProxyUpstreamURL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "accepts docker upstream", value: "http://myurls:8080/short"},
		{name: "accepts local upstream", value: "http://localhost:8080/short"},
		{name: "rejects external upstream", value: "https://example.com/short", wantErr: true},
		{name: "rejects credentials", value: "http://user:pass@myurls:8080/short", wantErr: true},
		{name: "rejects wrong path", value: "http://myurls:8080/other", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProxyUpstreamURL(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}
