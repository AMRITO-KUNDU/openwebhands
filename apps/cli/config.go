package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	yaml "github.com/goccy/go-yaml"

	"openwebhands/contracts"
	stagehand "openwebhands/sdk"
)

// Config: the handful of things a person can change.
//
// Every key here is read by something. A key nothing reads is worse than no key
// at all: it looks like a setting, it is documented like a setting, and turning
// it does nothing — which is indistinguishable from a bug.
type Config struct {
	Env         string
	Headless    bool
	Mode        string
	CDPURL      string
	Profile     string
	ProxyURL    string
	UserAgent   string
	BrowserArgs []string
	MaxElements int
	TimeoutMS   int
}

func defaults() Config {
	return Config{
		Env:         string(stagehand.Local),
		Headless:    true,
		Mode:        "launch",
		CDPURL:      "ws://127.0.0.1:9222",
		MaxElements: 400,
		TimeoutMS:   45000,
	}
}

// fileConfig mirrors config.yaml. Every field is a pointer so that a key which
// is absent stays distinguishable from one set to its zero value — "no opinion"
// versus "explicitly off".
type fileConfig struct {
	Env         *string   `yaml:"env"`
	Headless    *bool     `yaml:"headless"`
	Mode        *string   `yaml:"mode"`
	CDPURL      *string   `yaml:"cdp_url"`
	Profile     *string   `yaml:"profile"`
	ProxyURL    *string   `yaml:"proxy_url"`
	UserAgent   *string   `yaml:"user_agent"`
	BrowserArgs *[]string `yaml:"browser_args"`
	MaxElements *int      `yaml:"max_elements"`
	TimeoutMS   *int      `yaml:"timeout_ms"`
}

func (c *Config) applyFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f fileConfig
	if err := yaml.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("parse YAML: %w", err)
	}
	setStr := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	setBool := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	setInt := func(dst *int, v *int) {
		if v != nil {
			*dst = *v
		}
	}
	setStr(&c.Env, f.Env)
	setBool(&c.Headless, f.Headless)
	setStr(&c.Mode, f.Mode)
	setStr(&c.CDPURL, f.CDPURL)
	setStr(&c.Profile, f.Profile)
	setStr(&c.ProxyURL, f.ProxyURL)
	setStr(&c.UserAgent, f.UserAgent)
	setInt(&c.MaxElements, f.MaxElements)
	setInt(&c.TimeoutMS, f.TimeoutMS)
	if f.BrowserArgs != nil {
		c.BrowserArgs = *f.BrowserArgs
	}
	return nil
}

func (c *Config) applyEnv() error {
	if v := contracts.Env("ENV"); v != "" {
		c.Env = v
	}
	if v := contracts.Env("HEADLESS"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("OPENWEBHANDS_HEADLESS must be true or false, got %q", v)
		}
		c.Headless = b
	}
	if v := contracts.Env("MODE"); v != "" {
		c.Mode = v
	}
	if v := contracts.Env("CDP_URL"); v != "" {
		c.CDPURL = v
	}
	if v := contracts.Env("PROFILE"); v != "" {
		c.Profile = v
	}
	if v := contracts.Env("PROXY_URL"); v != "" {
		c.ProxyURL = v
	}
	if v := contracts.Env("USER_AGENT"); v != "" {
		c.UserAgent = v
	}
	if v := contracts.Env("BROWSER_ARGS"); v != "" {
		c.BrowserArgs = strings.Fields(v)
	}
	if v := contracts.Env("MAX_ELEMENTS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("OPENWEBHANDS_MAX_ELEMENTS must be a number, got %q", v)
		}
		c.MaxElements = n
	}
	if v := contracts.Env("TIMEOUT_MS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("OPENWEBHANDS_TIMEOUT_MS must be a number, got %q", v)
		}
		c.TimeoutMS = n
	}
	return nil
}

func loadConfig(path string) (Config, error) {
	cfg := defaults()
	useDefault := path == ""
	if path == "" {
		path = "config.yaml"
	}
	if err := cfg.applyFile(path); err != nil && !(useDefault && os.IsNotExist(err)) {
		return Config{}, fmt.Errorf("config %q: %w", path, err)
	}
	if err := cfg.applyEnv(); err != nil {
		return Config{}, err
	}
	if err := validateConfig(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func validateConfig(cfg Config) error {
	if cfg.Env != string(stagehand.Local) {
		return fmt.Errorf("unsupported env %q (this build runs LOCAL only)", cfg.Env)
	}
	if cfg.Mode != "launch" && cfg.Mode != "attach" {
		return fmt.Errorf("invalid mode %q (use launch or attach)", cfg.Mode)
	}
	if cfg.MaxElements <= 0 {
		return fmt.Errorf("max_elements must be greater than zero")
	}
	if cfg.TimeoutMS <= 0 {
		return fmt.Errorf("timeout_ms must be greater than zero")
	}
	return nil
}

func mustLoadConfig(path string) Config {
	cfg, err := loadConfig(path)
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	return cfg
}

// options turns the config into SDK options. This is the one place the two
// vocabularies meet.
func (c Config) options() []stagehand.Option {
	return []stagehand.Option{
		stagehand.WithEnv(stagehand.Env(c.Env)),
		stagehand.WithHeadless(c.Headless),
		stagehand.WithMode(c.Mode),
		stagehand.WithCDPURL(c.CDPURL),
		stagehand.WithUserDataDir(c.Profile),
		stagehand.WithProxy(c.ProxyURL),
		stagehand.WithUserAgent(c.UserAgent),
		stagehand.WithBrowserArgs(c.BrowserArgs...),
		stagehand.WithMaxElements(c.MaxElements),
		stagehand.WithTimeout(time.Duration(c.TimeoutMS) * time.Millisecond),
	}
}
