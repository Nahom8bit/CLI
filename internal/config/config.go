package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config holds the application configuration.
type Config struct {
	Model           string
	Theme           string
	Dangerous       bool
	Keymap          map[string][]string
	AllowedCommands []string
}

// Load loads the configuration from a file and environment variables.
func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml") // or json, toml, etc.

	// Set default values
	viper.SetDefault("Model", "default-model")
	viper.SetDefault("Theme", "dark")
	viper.SetDefault("Dangerous", false)

	// Environment variable binding
	viper.SetEnvPrefix("AICLI")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
