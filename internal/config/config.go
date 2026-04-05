package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"

	"github.com/murilloimparavel/gowa-cli/internal/privacy"
)

const (
	DefaultOutput  = "table"
	configFileName = "config"
	configFileType = "yaml"
)

type Config struct {
	v       *viper.Viper
	userSet map[string]bool // tracks keys explicitly set by the user
}

func New() (*Config, error) {
	v := viper.New()

	v.SetDefault("default_account", "default")
	v.SetDefault("device_id", "")
	v.SetDefault("output", DefaultOutput)
	v.SetDefault("risk_accepted", false)
	v.SetDefault("timeout", "30s")
	v.SetDefault("read_only", false)
	v.SetDefault("safety.auto_presence", true)
	v.SetDefault("audit.hash_recipients", true)
	v.SetDefault("audit.retention_days", 90)
	v.SetDefault("safety.auto_link_preview", true)
	v.SetDefault("privacy.default", "full")
	v.SetDefault("privacy.constraints", []privacy.Constraint{})

	v.SetEnvPrefix("GOWA")
	v.AutomaticEnv()

	// L-23: Explicit BindEnv so each config key maps to its GOWA_ env var.
	_ = v.BindEnv("device_id", "GOWA_DEVICE_ID")
	_ = v.BindEnv("output", "GOWA_OUTPUT")
	_ = v.BindEnv("risk_accepted", "GOWA_RISK_ACCEPTED")
	_ = v.BindEnv("timeout", "GOWA_TIMEOUT")
	_ = v.BindEnv("read_only", "GOWA_READ_ONLY")

	configDir, err := configPath()
	if err != nil {
		return &Config{v: v, userSet: make(map[string]bool)}, nil
	}

	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(configDir)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	// Mark keys loaded from the config file as user-set.
	cfg := &Config{v: v, userSet: make(map[string]bool)}
	for _, k := range v.AllKeys() {
		if v.InConfig(k) {
			cfg.userSet[k] = true
		}
	}
	return cfg, nil
}

func (c *Config) DefaultAccount() string { return c.v.GetString("default_account") }
func (c *Config) DeviceID() string       { return c.v.GetString("device_id") }
func (c *Config) OutputFormat() string { return c.v.GetString("output") }
func (c *Config) RiskAccepted() bool   { return c.v.GetBool("risk_accepted") }
func (c *Config) Timeout() string      { return c.v.GetString("timeout") }
func (c *Config) ReadOnly() bool       { return c.v.GetBool("read_only") }
func (c *Config) AutoPresence() bool     { return c.v.GetBool("safety.auto_presence") }
func (c *Config) AutoLinkPreview() bool  { return c.v.GetBool("safety.auto_link_preview") }
func (c *Config) AuditHashRecipients() bool { return c.v.GetBool("audit.hash_recipients") }
func (c *Config) AuditRetentionDays() int   { return c.v.GetInt("audit.retention_days") }

// PrivacyDefault returns the default privacy level.
func (c *Config) PrivacyDefault() string { return c.v.GetString("privacy.default") }

// PrivacyConstraints returns the list of privacy constraints from config.
func (c *Config) PrivacyConstraints() []privacy.Constraint {
	var constraints []privacy.Constraint
	_ = c.v.UnmarshalKey("privacy.constraints", &constraints)
	return constraints
}

// PrivacyEngine builds a ConstraintEngine from config.
func (c *Config) PrivacyEngine() *privacy.ConstraintEngine {
	return privacy.NewConstraintEngine(c.PrivacyDefault(), c.PrivacyConstraints())
}

// Aliases returns the map of alias name → JID from config.
func (c *Config) Aliases() map[string]string {
	return c.v.GetStringMapString("aliases")
}

// SetAlias adds or updates an alias in config.
func (c *Config) SetAlias(name, jid string) {
	aliases := c.Aliases()
	if aliases == nil {
		aliases = make(map[string]string)
	}
	aliases[name] = jid
	c.v.Set("aliases", aliases)
	c.userSet["aliases"] = true
}

// RemoveAlias removes an alias from config. Returns false if not found.
func (c *Config) RemoveAlias(name string) bool {
	aliases := c.Aliases()
	if _, ok := aliases[name]; !ok {
		return false
	}
	delete(aliases, name)
	c.v.Set("aliases", aliases)
	c.userSet["aliases"] = true
	return true
}

func (c *Config) Set(key, value string) {
	c.v.Set(key, value)
	c.userSet[key] = true
}

func (c *Config) SetValue(key string, value interface{}) {
	c.v.Set(key, value)
	c.userSet[key] = true
}

func (c *Config) GetBool(key string) bool {
	return c.v.GetBool(key)
}

// Save writes only user-modified keys to the config file, avoiding
// pollution with default values (L-24).
func (c *Config) Save() error {
	dir, err := configPath()
	if err != nil {
		return fmt.Errorf("resolving config dir: %w", err)
	}

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	fp := filepath.Join(dir, configFileName+"."+configFileType)

	// Build a viper instance with only user-set keys so defaults
	// are not persisted to disk.
	sparse := viper.New()
	for k := range c.userSet {
		sparse.Set(k, c.v.Get(k))
	}

	if err := sparse.WriteConfigAs(fp); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return os.Chmod(fp, 0600)
}

// ConfigPath returns the full path to the config file, propagating any
// error from the underlying configPath call (L-25).
func (c *Config) ConfigPath() (string, error) {
	dir, err := configPath()
	if err != nil {
		return "", fmt.Errorf("resolving config dir: %w", err)
	}
	return filepath.Join(dir, configFileName+"."+configFileType), nil
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gowa"), nil
}
