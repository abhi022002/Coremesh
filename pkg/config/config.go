package config

import (
	"bytes"
	"embed"
	"strings"

	"github.com/spf13/viper"
)

//go:embed values.yaml
var valuesYAML embed.FS

type Config struct {
	Server    ServerConfig
	Aerospike AerospikeConfig
}

type AerospikeConfig struct {
	Host      string
	Port      int
	Namespace string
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
	data, err := valuesYAML.ReadFile("values.yaml")
	if err != nil {
		return nil, err
	}

	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
		return nil, err
	}

	// Default values
	v.SetDefault("server.http.port", 8080)
	v.SetDefault("server.grpc.port", 50051)

	// Environment variable configuration
	v.SetEnvPrefix("COREMESH")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.BindEnv("server.http.port")
	v.BindEnv("server.grpc.port")
	v.BindEnv("aerospike.host")
	v.BindEnv("aerospike.port")
	v.BindEnv("aerospike.namespace")

	// Unmarshal into Config struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
