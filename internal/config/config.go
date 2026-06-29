package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	DefaultTemplateURL = "https://github.com/Calda-Development/go-templates.git"
	ConfigDir          = ".go-scaffolder"
	ConfigFileName     = "config"
)

type Config struct {
	TemplateURL string `mapstructure:"template_url"`
	SSHKey      string `mapstructure:"ssh_key"`
}

func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ConfigDir), nil
}

func Load(flagValue string) (Config, error) {
	if flagValue != "" {
		return Config{TemplateURL: flagValue}, nil
	}

	configDir, err := Dir()
	if err != nil {
		return Config{TemplateURL: DefaultTemplateURL}, nil
	}

	v := viper.New()
	v.SetConfigName(ConfigFileName)
	v.SetConfigType("yaml")
	v.AddConfigPath(configDir)
	v.SetDefault("template_url", DefaultTemplateURL)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return Config{}, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
