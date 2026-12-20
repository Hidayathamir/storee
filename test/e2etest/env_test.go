package e2etest

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func e2eBaseURL() string {
	if value := strings.TrimSpace(os.Getenv("E2E_BASE_URL")); value != "" {
		return strings.TrimSuffix(value, "/")
	}
	return "http://127.0.0.1:23001"
}

func e2eMailpitURL() string {
	if value := strings.TrimSpace(os.Getenv("E2E_MAILPIT_URL")); value != "" {
		return strings.TrimSuffix(value, "/")
	}
	return "http://127.0.0.1:28025/api/v1"
}

func apiURL(path string) string {
	return fmt.Sprintf("%s%s", e2eBaseURL(), path)
}

func e2eEnvInt(name string, fallback int) int {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

// The reason host-backed e2e defaults point at published dev ports is because the test process runs on the host while the app containers use service names.
func e2eDatabaseHost() string {
	if value := strings.TrimSpace(os.Getenv("E2E_DATABASE_HOST")); value != "" {
		return value
	}
	return "127.0.0.1"
}

func e2eDatabasePort() int {
	return e2eEnvInt("E2E_DATABASE_PORT", 25432)
}

func e2eRedisHost() string {
	if value := strings.TrimSpace(os.Getenv("E2E_REDIS_HOST")); value != "" {
		return value
	}
	return "127.0.0.1"
}

func e2eRedisPort() int {
	return e2eEnvInt("E2E_REDIS_PORT", 26379)
}
