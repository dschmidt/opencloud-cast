package defaults

import (
	"strings"

	"github.com/dschmidt/opencloud-cast/backend/pkg/config"
	"github.com/opencloud-eu/opencloud/pkg/shared"
)

// FullDefaultConfig returns the full default config.
func FullDefaultConfig() *config.Config {
	cfg := DefaultConfig()
	EnsureDefaults(cfg)
	Sanitize(cfg)
	return cfg
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *config.Config {
	return &config.Config{
		Commons: &shared.Commons{
			Log: &shared.Log{},
		},
		Debug: config.Debug{
			Addr: "127.0.0.1:9269",
		},
		Service: config.Service{
			Name: "cast",
		},
		HTTP: config.HTTP{
			Addr: "0.0.0.0:9112",
			CORS: config.CORS{
				AllowedOrigins:   []string{"*"},
				AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"},
				AllowedHeaders:   []string{"Authorization", "Origin", "Content-Type", "Accept", "X-Request-Id"},
				AllowCredentials: false,
			},
		},
		OpenCloud: config.OpenCloud{
			URL: "https://host.docker.internal:9200",
		},
	}
}

// EnsureDefaults runs before the environment variables are read.
func EnsureDefaults(_ *config.Config) {}

// Sanitize runs after the environment variables have been read.
func Sanitize(cfg *config.Config) {
	cfg.OpenCloud.URL = strings.TrimRight(cfg.OpenCloud.URL, "/")
	cfg.OpenCloud.InternalURL = strings.TrimRight(cfg.OpenCloud.InternalURL, "/")
	cfg.OwnTone.URL = strings.TrimRight(cfg.OwnTone.URL, "/")
}
