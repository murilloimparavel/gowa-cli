package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	DefaultAPIURL  = "http://localhost:3000"
	DefaultOutput  = "table"
	configFileName = "config"
	configFileType = "yaml"
)

type Config struct {
	v *viper.Viper
}

func New() (*Config, error) {
	v := viper.New()

	v.SetDefault("api_url", DefaultAPIURL)
	v.SetDefault("username", "")
	v.SetDefault("password", "")
	v.SetDefault("device_id", "")
	v.SetDefault("output", DefaultOutput)
	v.SetDefault("risk_accepted", false)
	v.SetDefault("timeout", "30s")

	v.SetEnvPrefix("GOWA")
	v.AutomaticEnv()

	configDir, err := configPath()
	if err != nil {
		return &Config{v: v}, nil
	}

	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(configDir)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	return &Config{v: v}, nil
}

func (c *Config) APIUrl() string      { return c.v.GetString("api_url") }
func (c *Config) Username() string    { return c.v.GetString("username") }
func (c *Config) Password() string    { return c.v.GetString("password") }
func (c *Config) DeviceID() string    { return c.v.GetString("device_id") }
func (c *Config) OutputFormat() string { return c.v.GetString("output") }
func (c *Config) RiskAccepted() bool   { return c.v.GetBool("risk_accepted") }
func (c *Config) Timeout() string       { return c.v.GetString("timeout") }

func (c *Config) Set(key, value string) {
	c.v.Set(key, value)
}

func (c *Config) SetValue(key string, value interface{}) {
	c.v.Set(key, value)
}

func (c *Config) GetBool(key string) bool {
	return c.v.GetBool(key)
}

func (c *Config) Save() error {
	dir, err := configPath()
	if err != nil {
		return fmt.Errorf("resolving config dir: %w", err)
	}

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	fp := filepath.Join(dir, configFileName+"."+configFileType)

	if err := c.v.WriteConfigAs(fp); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return os.Chmod(fp, 0600)
}

func (c *Config) ConfigPath() string {
	dir, _ := configPath()
	return filepath.Join(dir, configFileName+"."+configFileType)
}

func (c *Config) BindFlag(key, flag string) {
	c.v.Set(key, flag)
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gowa"), nil
}
