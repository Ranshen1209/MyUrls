package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestValidateCreateToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	originalToken := createToken
	defer func() { createToken = originalToken }()

	tests := []struct {
		name          string
		configured    string
		authorization string
		headerToken   string
		expected      bool
	}{
		{name: "fails closed without configured token", configured: "", authorization: "Bearer secret", expected: false},
		{name: "rejects missing token", configured: "secret", expected: false},
		{name: "rejects wrong bearer token", configured: "secret", authorization: "Bearer wrong", expected: false},
		{name: "rejects wrong scheme", configured: "secret", authorization: "Basic secret", expected: false},
		{name: "accepts bearer token", configured: "secret", authorization: "Bearer secret", expected: true},
		{name: "accepts compatibility header", configured: "secret", headerToken: "secret", expected: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createToken = tt.configured
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			request := httptest.NewRequest(http.MethodPost, "/short", nil)
			if tt.authorization != "" {
				request.Header.Set("Authorization", tt.authorization)
			}
			if tt.headerToken != "" {
				request.Header.Set(createTokenHeader, tt.headerToken)
			}
			context.Request = request

			assert.Equal(t, tt.expected, validateCreateToken(context))
		})
	}
}

func TestLongToShortHandlerRejectsMissingCreateToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	originalToken := createToken
	defer func() { createToken = originalToken }()
	createToken = "secret"

	form := url.Values{}
	form.Set("longUrl", "aHR0cHM6Ly9leGFtcGxlLmNvbQ==")
	request := httptest.NewRequest(http.MethodPost, "/short", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	LongToShortHandler()(ginContext(recorder, request))

	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "unauthorized")
}

func ginContext(recorder *httptest.ResponseRecorder, request *http.Request) *gin.Context {
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request
	return context
}
