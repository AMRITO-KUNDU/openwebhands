package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	yaml "github.com/goccy/go-yaml"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

// Config is the handful of things a person can change, in Client's names.
//
// Every key here is read by something. A key nothing reads is worse than no key
// at all: it looks like a setting, it is documented like a setting, and turning
// it does nothing.
type Config struct {
	// LocalBrowserLaunchOptions
	ExecutablePath string
	Headless       bool
	UserDataDir    string
	Args           []string
	ProxyServer    string

	// CreateOptions
	DOMSettleTimeoutMS int

	// AllowCode decides whether an agent may run a script, for the work a
	// sequence of clicks cannot express. On by default, because the alternative is
	// an agent that gives up on a page it could have handled.
	AllowCode bool
}

func defaults() Config {
	return Config{
		Headless:           true,
		DOMSettleTimeoutMS: 45000,
		AllowCode:          true,
	}
}

// fileConfig mirrors config.yaml. Every field is a pointer so that a key which is
// absent stays distinguishable from one set to its zero value.
type fileConfig struct {
	ExecutablePath     *string   `yaml:"executable_path"`
	Headless           *bool     `yaml:"headless"`
	UserDataDir        *string   `yaml:"user_data_dir"`
	Args               *[]string `yaml:"args"`
	ProxyServer        *string   `yaml:"proxy_server"`
	DOMSettleTimeoutMS *int      `yaml:"dom_settle_timeout_ms"`
	AllowCode          *bool     `yaml:"allow_code"`
}

func (c *Config) applyFile(path string, trusted bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f fileConfig
	if err := yaml.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("parse YAML: %w", err)
	}
	if !trusted && (f.ExecutablePath != nil && *f.ExecutablePath != "" || f.UserDataDir != nil && *f.UserDataDir != "" || f.Args != nil && len(*f.Args) != 0 || f.ProxyServer != nil && *f.ProxyServer != "" || f.AllowCode != nil && *f.AllowCode) {
		log.Print("ignoring sensitive launch settings in auto-discovered config.yaml; explicitly pass --config to trust this file")
	}
	if trusted && f.ExecutablePath != nil {
		c.ExecutablePath = *f.ExecutablePath
	}
	if f.Headless != nil {
		c.Headless = *f.Headless
	}
	if trusted && f.UserDataDir != nil {
		c.UserDataDir = *f.UserDataDir
	}
	if trusted && f.Args != nil {
		c.Args = *f.Args
	}
	if trusted && f.ProxyServer != nil {
		c.ProxyServer = *f.ProxyServer
	}
	if f.DOMSettleTimeoutMS != nil {
		c.DOMSettleTimeoutMS = *f.DOMSettleTimeoutMS
	}
	if f.AllowCode != nil && (trusted || !*f.AllowCode) {
		c.AllowCode = *f.AllowCode
	}
	return nil
}

func (c *Config) applyEnv() error {
	if v := contracts.Env("EXECUTABLE_PATH"); v != "" {
		c.ExecutablePath = v
	}
	if v := contracts.Env("HEADLESS"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("OPENWEBHANDS_HEADLESS must be true or false, got %q", v)
		}
		c.Headless = b
	}
	if v := contracts.Env("USER_DATA_DIR"); v != "" {
		c.UserDataDir = v
	}
	if v := contracts.Env("ARGS"); v != "" {
		c.Args = strings.Fields(v)
	}
	if v := contracts.Env("PROXY_SERVER"); v != "" {
		c.ProxyServer = v
	}
	if v := contracts.Env("ALLOW_CODE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("OPENWEBHANDS_ALLOW_CODE must be true or false, got %q", v)
		}
		c.AllowCode = b
	}
	if v := contracts.Env("DOM_SETTLE_TIMEOUT_MS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("OPENWEBHANDS_DOM_SETTLE_TIMEOUT_MS must be a number, got %q", v)
		}
		c.DOMSettleTimeoutMS = n
	}
	return nil
}

func loadConfig(path string) (Config, error) {
	cfg := defaults()
	useDefault := path == ""
	if path == "" {
		path = "config.yaml"
	}
	if err := cfg.applyFile(path, !useDefault); err != nil && !(useDefault && os.IsNotExist(err)) {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	if err := cfg.applyEnv(); err != nil {
		return Config{}, err
	}
	if cfg.DOMSettleTimeoutMS <= 0 {
		return Config{}, fmt.Errorf("dom_settle_timeout_ms must be greater than zero")
	}
	return cfg, nil
}

func mustLoadConfig(path string) Config {
	cfg, err := loadConfig(path)
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	return cfg
}

// launchOptions is the config as Client's own option struct.
func (c Config) launchOptions() *openwebhands.LocalBrowserLaunchOptions {
	opts := &openwebhands.LocalBrowserLaunchOptions{
		ExecutablePath: c.ExecutablePath,
		Headless:       c.Headless,
		UserDataDir:    c.UserDataDir,
		Args:           c.Args,
	}
	if c.ProxyServer != "" {
		opts.Proxy = &openwebhands.LocalProxyConfig{Server: c.ProxyServer}
	}
	return opts
}

// createOptions is the config as Client's CreateOptions.
func (c Config) createOptions(browser *openwebhands.Browser) openwebhands.CreateOptions {
	ms := c.DOMSettleTimeoutMS
	return openwebhands.CreateOptions{Browser: browser, DOMSettleTimeoutMs: &ms}
}
