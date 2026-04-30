package main

import (
	"errors"
	"net/url"
	"regexp"
)

var shortKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func validateLongURL(value string) error {
	parsedURL, err := url.ParseRequestURI(value)
	if err != nil {
		return err
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("URL scheme must be http or https")
	}

	if parsedURL.Host == "" {
		return errors.New("URL host is required")
	}

	return nil
}

func validateShortKey(value string) error {
	if value == "" {
		return nil
	}

	if value == "short" || value == "logo.png" {
		return errors.New("short key is reserved")
	}

	if !shortKeyPattern.MatchString(value) {
		return errors.New("short key must be 1-64 URL-safe characters")
	}

	return nil
}
