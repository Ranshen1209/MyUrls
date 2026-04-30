package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"strings"

	"github.com/gin-gonic/gin"
)

const createTokenHeader = "X-MyUrls-Token"

func validateCreateToken(c *gin.Context) bool {
	if createToken == "" {
		return false
	}

	token := bearerToken(c.GetHeader("Authorization"))
	if token == "" {
		token = c.GetHeader(createTokenHeader)
	}

	if token == "" {
		return false
	}

	return constantTimeTokenEqual(createToken, token)
}

func constantTimeTokenEqual(expected string, actual string) bool {
	if expected == "" || actual == "" {
		return false
	}

	expectedHash := sha256.Sum256([]byte(expected))
	actualHash := sha256.Sum256([]byte(actual))
	return subtle.ConstantTimeCompare(expectedHash[:], actualHash[:]) == 1
}

func bearerToken(header string) string {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return ""
	}

	return token
}
