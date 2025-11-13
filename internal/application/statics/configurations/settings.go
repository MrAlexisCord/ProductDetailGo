package configurations

import "project/internal/infrastructure/config"

// Static settings equivalent to .NET static classes
// For compatibility with existing code patterns

var (
	// ApiAuthSettings equivalent to .NET ApiAuthSettings
	ApiAuthSettings = struct {
		ApiKey         string
		CorsPolicyName string
		Origin         string
	}{}
	
	// DbSettings equivalent to .NET DbSettings
	DbSettings = struct {
		DefaultConnection string
		TimeoutInMinutes  int
	}{}
)

// ConfigureApiSettings populates static settings from configuration
// Equivalent to .NET ConfigureSettingsExtension.ConfigureApiSettings()
func ConfigureApiSettings(cfg *config.Config) {
	// ApiAuth settings
	ApiAuthSettings.ApiKey = cfg.ApiAuth.ApiKey
	ApiAuthSettings.CorsPolicyName = cfg.ApiAuth.CorsPolicyName
	ApiAuthSettings.Origin = cfg.ApiAuth.Origin
	
	// Database settings
	DbSettings.DefaultConnection = cfg.Database.DefaultConnection
	DbSettings.TimeoutInMinutes = cfg.Database.TimeoutInMinutes
}