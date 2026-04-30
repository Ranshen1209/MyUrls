package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateLongURL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "accepts https URL", value: "https://example.com/path?x=1"},
		{name: "accepts http URL", value: "http://example.com"},
		{name: "rejects empty URL", value: "", wantErr: true},
		{name: "rejects relative URL", value: "/local/path", wantErr: true},
		{name: "rejects javascript URL", value: "javascript:alert(1)", wantErr: true},
		{name: "rejects URL without host", value: "https:///path", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLongURL(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestValidateShortKey(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "accepts empty generated key", value: ""},
		{name: "accepts letters numbers dash underscore", value: "Abc_123-def"},
		{name: "rejects slash", value: "a/b", wantErr: true},
		{name: "rejects query delimiter", value: "a?b", wantErr: true},
		{name: "rejects reserved short path", value: "short", wantErr: true},
		{name: "rejects too long key", value: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateShortKey(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}
