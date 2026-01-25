package config

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Port      string    `mapstructure:"port"`
	Auth      Auth      `mapstructure:"auth"`
	GitOps    GitOps    `mapstructure:"gitops"`
	WorkDir   string    `mapstructure:"work_dir"`
	GitHub    GitHub    `mapstructure:"github"`
	GitHubApp GitHubApp `mapstructure:"github_app"`
	Supabase  Supabase  `mapstructure:"supabase"`
	ArgoCD    ArgoCD    `mapstructure:"argocd"`
	FakeMode  FakeMode  `mapstructure:"fake_mode"`
}

type Auth struct {
	Enabled    bool   `mapstructure:"enabled"`
	Provider   string `mapstructure:"provider"`
	JWKSURL    string `mapstructure:"jwks_url"`
	Issuer     string `mapstructure:"issuer"`
	Audience   string `mapstructure:"audience"`
	HMACSecret string `mapstructure:"hmac_secret"`
	SkipVerify bool   `mapstructure:"skip_verify"`
}

type GitOps struct {
	DefaultRepo   string `mapstructure:"default_repo"`
	DefaultBranch string `mapstructure:"default_branch"`
	BasePath      string `mapstructure:"base_path"`
}

type GitHub struct {
	Token    string `mapstructure:"token"`
	Username string `mapstructure:"username"`
	Email    string `mapstructure:"email"`
}

type GitHubApp struct {
	AppID          string `mapstructure:"app_id"`
	InstallationID string `mapstructure:"installation_id"`
	PrivateKeyPath string `mapstructure:"private_key_path"`
}

// Supabase configuration for storing platform status
type Supabase struct {
	Enabled    bool   `mapstructure:"enabled"`
	URL        string `mapstructure:"url"`
	AnonKey    string `mapstructure:"anon_key"`
	ServiceKey string `mapstructure:"service_key"`
}

// ArgoCD configuration for checking sync status
type ArgoCD struct {
	Server   string `mapstructure:"server"`
	Token    string `mapstructure:"token"`
	Insecure bool   `mapstructure:"insecure"`
}

// FakeMode configuration for simulating the provisioning pipeline
type FakeMode struct {
	Enabled          bool `mapstructure:"enabled"`
	StepDelaySeconds int  `mapstructure:"step_delay_seconds"`
}

func Load() *Config {
	cfg := &Config{
		Port: viper.GetString("port"),
		Auth: Auth{
			Enabled:    getBoolEnvOrConfig("AUTH_ENABLED", "auth.enabled"),
			Provider:   getEnvOrConfig("AUTH_PROVIDER", "auth.provider"),
			JWKSURL:    getEnvOrConfig("AUTH_JWKS_URL", "auth.jwks_url"),
			Issuer:     getEnvOrConfig("AUTH_ISSUER", "auth.issuer"),
			Audience:   getEnvOrConfig("AUTH_AUDIENCE", "auth.audience"),
			HMACSecret: getEnvOrConfig("AUTH_HMAC_SECRET", "auth.hmac_secret"),
			SkipVerify: getBoolEnvOrConfig("AUTH_SKIP_VERIFY", "auth.skip_verify"),
		},
		GitOps: GitOps{
			DefaultRepo:   viper.GetString("gitops.default_repo"),
			DefaultBranch: viper.GetString("gitops.default_branch"),
			BasePath:      viper.GetString("gitops.base_path"),
		},
		WorkDir: viper.GetString("work_dir"),
		GitHub: GitHub{
			Token:    getEnvOrConfig("GITHUB_TOKEN", "github.token"),
			Username: getEnvOrConfig("GITHUB_USERNAME", "github.username"),
			Email:    getEnvOrConfig("GITHUB_EMAIL", "github.email"),
		},
		GitHubApp: GitHubApp{
			AppID:          getEnvOrConfig("GITHUB_APP_ID", "github_app.app_id"),
			InstallationID: getEnvOrConfig("GITHUB_INSTALLATION_ID", "github_app.installation_id"),
			PrivateKeyPath: getEnvOrConfig("GITHUB_APP_PRIVATE_KEY_PATH", "github_app.private_key_path"),
		},
		Supabase: Supabase{
			Enabled:    viper.GetBool("supabase.enabled"),
			URL:        getEnvOrConfig("SUPABASE_URL", "supabase.url"),
			AnonKey:    getEnvOrConfig("SUPABASE_ANON_KEY", "supabase.anon_key"),
			ServiceKey: getEnvOrConfig("SUPABASE_SERVICE_KEY", "supabase.service_key"),
		},
		ArgoCD: ArgoCD{
			Server:   getEnvOrConfig("ARGOCD_SERVER", "argocd.server"),
			Token:    getEnvOrConfig("ARGOCD_TOKEN", "argocd.token"),
			Insecure: viper.GetBool("argocd.insecure"),
		},
		FakeMode: FakeMode{
			Enabled:          viper.GetBool("fake_mode.enabled"),
			StepDelaySeconds: viper.GetInt("fake_mode.step_delay_seconds"),
		},
	}

	// Set defaults
	if cfg.Port == "" {
		cfg.Port = "8081"
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = "/tmp/origin"
	}
	if cfg.GitOps.DefaultBranch == "" {
		cfg.GitOps.DefaultBranch = "main"
	}
	if cfg.GitOps.BasePath == "" {
		cfg.GitOps.BasePath = "crossplane/environments"
	}

	return cfg
}

// getEnvOrConfig gets value from environment variable or config
func getEnvOrConfig(envKey, configKey string) string {
	if value := os.Getenv(envKey); value != "" {
		return value
	}
	return viper.GetString(configKey)
}

// getBoolEnvOrConfig returns the environment variable value as bool if set, otherwise falls back to config file
func getBoolEnvOrConfig(envKey, configKey string) bool {
	if val := os.Getenv(envKey); val != "" {
		return val == "true" || val == "TRUE" || val == "1"
	}
	return viper.GetBool(configKey)
}

// UseGitHubApp returns true if GitHub App authentication is configured
func (c *Config) UseGitHubApp() bool {
	return c.GitHubApp.AppID != "" && c.GitHubApp.InstallationID != "" && c.GitHubApp.PrivateKeyPath != ""
}
