package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	HTTP HTTPConfig
	GRPC GRPCConfig
}

type HTTPConfig struct {
	Port int
}

type GRPCConfig struct {
	Port int
}

func Load() (*Config, error) {
	v := viper.New()

	// YAML configuration file
	v.SetConfigFile("pkg/config/values.yaml")

	// Default values
	v.SetDefault("server.http.port", 8080)
	v.SetDefault("server.grpc.port", 50051)

	// Environment variable configuration
	v.SetEnvPrefix("COREMESH")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.BindEnv("server.http.port")
	v.BindEnv("server.grpc.port")

	// Read YAML file
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	// Unmarshal into Config struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
