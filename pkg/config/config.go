package config

import (
	"maps"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	RepoURL       string            `mapstructure:"repo_url"`
	Branch        string            `mapstructure:"branch"`
	Workdir       string            `mapstructure:"workdir"`
	PollInterval  string            `mapstructure:"poll_interval"`
	Host          string            `mapstructure:"host"`
	Sudo          bool              `mapstructure:"sudo"`
	BuildTimeout  string            `mapstructure:"build_timeout"`
	SwitchTimeout string            `mapstructure:"switch_timeout"`
	ExtraEnv      map[string]string `mapstructure:"extra_env"`
	HTTPListen    string            `mapstructure:"http_listen"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)

	// Sensible defaults (can be overridden by file/env)
	v.SetDefault("poll_interval", "2m")
	v.SetDefault("build_timeout", "30m")
	v.SetDefault("switch_timeout", "10m")
	v.SetDefault("http_listen", "127.0.0.1:8080")

	// Enable ENV overrides with prefix NIXGITOPS_
	v.SetEnvPrefix("NIXGITOPS")
	// Convert env keys like NIXGITOPS_HTTP_LISTEN -> http_listen
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Read file (required). If you want to make it optional, check os.IsNotExist.
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Post-process: default hostname
	if cfg.Host == "" {
		if h, _ := os.Hostname(); h != "" {
			cfg.Host = h
		}
	}

	// Overlay EXTRA_ENV from environment: NIXGITOPS_EXTRAENV_<KEY>=value
	// (e.g., NIXGITOPS_EXTRAENV_NIX_CONFIG="experimental-features = nix-command flakes")
	extraFromEnv := collectExtraEnvFromEnv()
	if len(extraFromEnv) > 0 {
		if cfg.ExtraEnv == nil {
			cfg.ExtraEnv = map[string]string{}
		}
		maps.Copy(cfg.ExtraEnv, extraFromEnv)
	}

	return &cfg, nil
}

func collectExtraEnvFromEnv() map[string]string {
	const prefix = "NIXGITOPS_EXTRAENV_"
	out := map[string]string{}
	for _, kv := range os.Environ() {
		// kv is KEY=VALUE
		if !strings.HasPrefix(kv, prefix) {
			continue
		}
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimPrefix(parts[0], prefix)
		if key == "" {
			continue
		}
		out[key] = parts[1]
	}
	return out
}
