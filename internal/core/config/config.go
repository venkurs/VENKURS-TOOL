// Package config — centralized configuration loader
// Spec: §1 Infrastructure, §2 Databases, §5 Security
package config

import (
	"os"
	"strings"
)

// APIConfig holds HTTP API server settings.
type APIConfig struct {
	APIHost      string
	APIPort      string
	LogFormat    string
	CORSOrigins  string
	MTLSEnabled  bool
	DatabaseURL  string
	Neo4jURI     string
	QdrantURL    string
	TemporalHost string
}

// WorkerConfig holds Temporal worker settings.
type WorkerConfig struct {
	TemporalHost     string
	TemporalNamespace string
	TemporalTaskQueue string
}

// LoadAPI reads API configuration from environment.
func LoadAPI() APIConfig {
	return APIConfig{
		APIHost:      getEnv("API_HOST", "0.0.0.0"),
		APIPort:      getEnv("API_PORT", "8080"),
		LogFormat:    getEnv("LOG_FORMAT", "json"),
		CORSOrigins:  getEnv("CORS_ORIGINS", "http://localhost:3000"),
		MTLSEnabled:  getEnv("MTLS_ENABLED", "false") == "true",
		DatabaseURL:  getEnv("DATABASE_URL", ""),
		Neo4jURI:     getEnv("NEO4J_URI", "bolt://localhost:7687"),
		QdrantURL:    getEnv("QDRANT_URL", "http://localhost:6333"),
		TemporalHost: getEnv("TEMPORAL_HOST", "localhost:7233"),
	}
}

// LoadWorker reads Temporal worker configuration.
func LoadWorker() WorkerConfig {
	return WorkerConfig{
		TemporalHost:      getEnv("TEMPORAL_HOST", "localhost:7233"),
		TemporalNamespace: getEnv("TEMPORAL_NAMESPACE", "default"),
		TemporalTaskQueue: getEnv("TEMPORAL_TASK_QUEUE", "ares-osint"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// SplitCSV splits comma-separated env values.
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
