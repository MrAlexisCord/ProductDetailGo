package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
// Equivalent to .NET IOptions pattern with specific settings
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	ApiAuth  ApiAuthConfig  `mapstructure:"api_auth"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port string `mapstructure:"port" validate:"required"`
}

// DatabaseConfig holds database-related configuration
// Matches .NET DbSettings
type DatabaseConfig struct {
	DefaultConnection string `mapstructure:"default_connection" validate:"required"`
	TimeoutInMinutes  int    `mapstructure:"timeout_in_minutes"`
}

// ApiAuthConfig holds API authentication configuration
// Matches .NET ApiAuthSettings
type ApiAuthConfig struct {
	ApiKey         string `mapstructure:"api_key" validate:"required"`
	CorsPolicyName string `mapstructure:"cors_policy_name" validate:"required"`
	Origin         string `mapstructure:"origin" validate:"required"`
}

// LoadConfig loads configuration from files and environment variables
// Equivalent to .NET IConfiguration with environment variable precedence
func LoadConfig() (*Config, error) {
	viper.SetConfigName("appsettings")
	viper.SetConfigType("json")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")
	
	// Environment variables override (matching .NET pattern)
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	
	// Bind specific environment variables (exact same names as .NET)
	viper.BindEnv("api_auth.api_key", "API_KEY")
	viper.BindEnv("api_auth.cors_policy_name", "CORS_POLICY_NAME") 
	viper.BindEnv("api_auth.origin", "CORS_ORIGIN")
	viper.BindEnv("database.default_connection", "DEFAULT_CONNECTION")
	viper.BindEnv("database.timeout_in_minutes", "DB_TIMEOUT_IN_MINUTES")
	
	// Read configuration file (optional - env vars can override)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Continue without config file - use env vars only
	}
	
	var config Config
	err := viper.Unmarshal(&config)
	if err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}
	
	// Validate required fields (like EnvirontmentHelper validation)
	if err := validateConfig(&config); err != nil {
		return nil, err
	}
	
	return &config, nil
}

// validateConfig validates required configuration fields
// Equivalent to EnvirontmentHelper.GetEnvironmentValue() validation
func validateConfig(config *Config) error {
	if config.ApiAuth.ApiKey == "" {
		return fmt.Errorf("variable API_KEY no existe")
	}
	if config.Database.DefaultConnection == "" {
		return fmt.Errorf("variable DEFAULT_CONNECTION no existe")  
	}
	if config.ApiAuth.CorsPolicyName == "" {
		return fmt.Errorf("variable CORS_POLICY_NAME no existe")
	}
	if config.ApiAuth.Origin == "" {
		return fmt.Errorf("variable CORS_ORIGIN no existe")
	}
	return nil
}

// Environment helper functions equivalent to .NET EnvirontmentHelper

// GetEnvironmentValue gets an environment variable value
// Equivalent to .NET EnvirontmentHelper.GetEnvironmentValue()
func GetEnvironmentValue(variable string) (string, error) {
	value := os.Getenv(variable)
	if value == "" {
		return "", fmt.Errorf("variable %s no existe", variable)
	}
	return value, nil
}

// GetIntValueFromEnvVariable gets an integer environment variable value
// Equivalent to .NET EnvirontmentHelper.GetIntValueFromEnvVariable()
func GetIntValueFromEnvVariable(variable string) (int, error) {
	stringValue, err := GetEnvironmentValue(variable)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(stringValue)
}