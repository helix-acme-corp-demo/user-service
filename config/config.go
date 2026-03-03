package config

// Config holds configuration values for the user-service.
type Config struct {
	Port      string
	JWTSecret string
}

// Load returns configuration with default values.
func Load() Config {
	return Config{
		Port:      "8081",
		JWTSecret: "acme-corp-secret-key-change-in-production",
	}
}
