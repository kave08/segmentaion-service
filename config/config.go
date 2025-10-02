package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/mitchellh/mapstructure"

	"github.com/spf13/viper"
)

var Cfg config


// Config holds application configuration
type config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Cleanup CleanupConfig `mapstructure:"cleanup"`
}

// ServerConfig holds server-specific configuration
type ServerConfig struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// CleanupConfig holds cleanup service configuration
type CleanupConfig struct {
	Interval time.Duration `mapstructure:"interval"`
}

// Initialize sets up Viper with config paths, defaults, and environment bindings
// This should be called before Load() to ensure Viper is properly configured
// configFile: optional explicit config file path (empty string to use default paths)
func LoadConfig(configPath string) *config {
	viper.SetEnvPrefix("MONEY")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	viper.SetConfigFile(configPath)
	viper.AddConfigPath(".")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	err := viper.MergeInConfig()
	if err != nil {
		fmt.Println("Error in reading config")
		panic(err)
	}

	err = viper.Unmarshal(&Cfg, viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
		mapstructure.StringToTimeHookFunc(time.RFC3339), // will fix the issue with "{RFC3339}" string that are time.Time in config
	)))
	if err != nil {
		fmt.Println("Error in unmarshaling config")
		panic(err)
	}

	return &Cfg
}
