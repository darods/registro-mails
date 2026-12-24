package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LoadDotEnv reads KEY=VALUE pairs from the first .env file found in
// the working directory or its parent. Existing environment variables win.
func LoadDotEnv() {
	for _, path := range []string{".env", "../.env"} {
		if loadDotEnvFile(path) {
			return
		}
	}
}

func loadDotEnvFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
	return true
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// ZincConfig returns ZincSearch connection settings for the search API.
func ZincConfig() (baseURL, user, password, index, searchStart, searchEnd string, err error) {
	baseURL = strings.TrimRight(envOr("ZINC_URL", "http://localhost:4080"), "/")
	user = envOr("ZINC_USER", "admin")
	password = os.Getenv("ZINC_PASSWORD")
	index = envOr("ZINC_INDEX", "emails3")
	searchStart = envOr("ZINC_SEARCH_START", "1970-01-01T00:00:00Z")
	searchEnd = envOr("ZINC_SEARCH_END", "2099-12-31T23:59:59Z")
	if password == "" {
		return "", "", "", "", "", "", fmt.Errorf("ZINC_PASSWORD is required (copy .env.example to .env)")
	}
	return baseURL, user, password, index, searchStart, searchEnd, nil
}
