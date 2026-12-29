package config

import (
	"context"

	"github.com/opencloud-eu/opencloud/pkg/shared"
)

// Config combines all available configuration parts.
type Config struct {
	Commons *shared.Commons `yaml:"-"` // don't use this directly as configuration for a service

	Service Service `yaml:"-"`

	LogLevel string `yaml:"loglevel" env:"OC_LOG_LEVEL;CAST_LOG_LEVEL" desc:"The log level. Valid values are: 'panic', 'fatal', 'error', 'warn', 'info', 'debug', 'trace'."`
	Debug    Debug  `yaml:"debug"`

	HTTP HTTP `yaml:"http"`

	OpenCloud OpenCloud `yaml:"opencloud"`

	GroupID string `yaml:"group_id" env:"CAST_GROUP_ID" desc:"The ID of the OpenCloud group whose members may use the devices of this service. Nobody may use them while it is empty."`

	DeviceURL string `yaml:"device_url" env:"CAST_DEVICE_URL" desc:"The address under which the devices reach this service, when it differs from the address of OpenCloud. A device fetches what it plays through it."`

	OwnTone OwnTone `yaml:"owntone"`

	MPD MPD `yaml:"mpd"`

	Context context.Context `yaml:"-"`
}

// Service defines the service name.
type Service struct {
	Name string
}

// Debug defines the available debug configuration.
type Debug struct {
	Addr   string `yaml:"addr" env:"CAST_DEBUG_ADDR" desc:"Bind address of the debug server."`
	Token  string `yaml:"token" env:"CAST_DEBUG_TOKEN" desc:"Token to secure the metrics endpoint."`
	Pprof  bool   `yaml:"pprof" env:"CAST_DEBUG_PPROF" desc:"Enables pprof."`
	Zpages bool   `yaml:"zpages" env:"CAST_DEBUG_ZPAGES" desc:"Enables zpages."`
}

// HTTP defines the available http configuration.
type HTTP struct {
	Addr string `yaml:"addr" env:"CAST_HTTP_ADDR" desc:"The bind address of the HTTP service."`
	CORS CORS   `yaml:"cors"`
}

// CORS defines the available cors configuration.
type CORS struct {
	AllowedOrigins   []string `yaml:"allow_origins" env:"OC_CORS_ALLOW_ORIGINS;CAST_CORS_ALLOW_ORIGINS"`
	AllowedMethods   []string `yaml:"allow_methods" env:"OC_CORS_ALLOW_METHODS;CAST_CORS_ALLOW_METHODS"`
	AllowedHeaders   []string `yaml:"allow_headers" env:"OC_CORS_ALLOW_HEADERS;CAST_CORS_ALLOW_HEADERS"`
	AllowCredentials bool     `yaml:"allow_credentials" env:"OC_CORS_ALLOW_CREDENTIALS;CAST_CORS_ALLOW_CREDENTIALS"`
}

// OpenCloud defines how to reach OpenCloud.
type OpenCloud struct {
	URL         string `yaml:"url" env:"OC_URL;CAST_OPENCLOUD_URL" desc:"Base URL of the OpenCloud instance (used for Graph API calls)."`
	InternalURL string `yaml:"internal_url" env:"OC_INTERNAL_URL;CAST_OPENCLOUD_INTERNAL_URL" desc:"Optional internal URL used for service-to-service traffic (defaults to URL)."`
	Insecure    bool   `yaml:"insecure" env:"OC_INSECURE;CAST_INSECURE" desc:"Skip TLS verification when talking to OpenCloud (self-signed certs in dev)."`
}

// OwnTone defines the OwnTone servers whose speakers the service plays on.
type OwnTone struct {
	URLs []string `yaml:"urls" env:"CAST_OWNTONE_URLS" desc:"The addresses of the JSON API of OwnTone servers, separated by commas, like 'http://owntone:3689'. The service plays on the speakers of those servers. An entry can start with the name that users see, as in 'Home=http://owntone:3689': without one the name of the library is shown, and several servers need a name each. OwnTone has no passwords, so the addresses should only be reachable for the service. Without it there is no such device."`
}

// MPD defines the Music Player Daemons whose outputs the service plays on.
type MPD struct {
	Addrs []string `yaml:"addrs" env:"CAST_MPD_ADDRS" desc:"The addresses of Music Player Daemons, separated by commas, like 'mpd:6600'. The service plays on the outputs of those MPDs. An entry can start with the name that users see, as in 'Home=mpd:6600': without one the device is called 'MPD', and several MPDs need a name each. A password goes in front of the address, as MPD itself writes it: 'Home=secret@mpd:6600'. Without it there is no such device."`
}
