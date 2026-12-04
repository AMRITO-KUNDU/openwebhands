package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	yaml "github.com/goccy/go-yaml"

	"openwebhands/contracts"
)

// Configuration: the handful of things a person can change.
//
// It reads a YAML file, then the environment over it. Everything here was in
// main.go, which made the program's actual entry point hard to find.

// Config holds the application configuration. Precedence:
// built-in defaults < config file < environment variables.
type Config struct {
	BrowserMode string
	CDPURL      string
	Headless    bool
	// Mode is "launch" (default) or "attach".
	Mode string
	// Proxy and UserAgent are optional; Proxy needs launch mode.
	Proxy     string
	UserAgent string
	// Extensions are unpacked extension directories to load into the browser.
	// Launch mode only, because a browser we merely attached to is already running.
	Extensions []string

	// BrowserArgs are extra flags for a browser we launch: --no-sandbox in a
	// container, --ignore-certificate-errors behind a proxy that re-signs TLS.
	// Launch mode only, for the same reason as Extensions.
	BrowserArgs []string

	// Deployment limits.
	// ExtensionAddr is the loopback address the browser extension dials.
	ExtensionAddr string

	// WorkspaceIdleMinutes frees a client's tab after this much inactivity.

	// token and keys so they do not appear in `ps`.

	// Quotas, enforced per tenant. Zero means that limit is off.

	// Profile is a persistent browser profile directory.
	Profile string

	// Record keeps a replayable timeline of the session.
	Record bool
}

func defaults() Config {
	return Config{
		BrowserMode: "chrome",
		CDPURL:      "ws://127.0.0.1:9222",
		Headless:    true,
		Mode:        "launch",

	}
}

// fileConfig mirrors config.yaml. Every field is a pointer so that a key which
// is absent stays distinguishable from one set to its zero value — "no opinion"
// versus "explicitly off".
type fileConfig struct {
	BrowserMode   *string `yaml:"browser_mode"`
	CDPURL        *string `yaml:"cdp_url"`
	Headless      *bool   `yaml:"headless"`
	Mode          *string `yaml:"mode"`
	Proxy         *string `yaml:"proxy"`
	ProxyURL      *string `yaml:"proxy_url"`
	UserAgent     *string `yaml:"user_agent"`
	Profile       *string   `yaml:"profile"`
	Record        *bool     `yaml:"record"`
	BrowserArgs   *[]string `yaml:"browser_args"`
}

// applyFile reads config.yaml over the defaults. A real YAML parser does the
// reading now: the hand-rolled line splitter this replaces could not tell a
// quoted value from a trailing comment without a special case for each, and it
// had already missed a key — the shipped file says `proxy_url`, while the parser
// looked for `proxy`, so a proxy set in the file silently did nothing.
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
	setStr(&c.BrowserMode, f.BrowserMode)
	setStr(&c.CDPURL, f.CDPURL)
	setBool(&c.Headless, f.Headless)
	setStr(&c.Mode, f.Mode)
	setStr(&c.Proxy, f.Proxy)
	setStr(&c.Proxy, f.ProxyURL) // the key the shipped config.yaml actually uses
	setStr(&c.UserAgent, f.UserAgent)
	if f.BrowserArgs != nil {
		c.BrowserArgs = *f.BrowserArgs
	}
	if f.BrowserArgs != nil {
		c.BrowserArgs = *f.BrowserArgs
	}
	setStr(&c.Profile, f.Profile)
	setBool(&c.Record, f.Record)
	return nil
}

func (c *Config) applyEnv() error {
	setBool := func(name, value string, dst *bool) error {
		if value == "" {
			return nil
		}
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("%s must be true or false, got %q", name, value)
		}
		*dst = b
		return nil
	}
	if v := os.Getenv("BROWSER_MODE"); v != "" {
		c.BrowserMode = v
	}
	if v := os.Getenv("CDP_URL"); v != "" {
		c.CDPURL = v
	}
	if v := os.Getenv("PINCHTAB_URL"); v != "" {
	}
	if err := setBool("HEADLESS", os.Getenv("HEADLESS"), &c.Headless); err != nil {
		return err
	}
	if v := os.Getenv("BROWSER_LAUNCH_MODE"); v != "" {
		c.Mode = v
	}
	if err := setBool("OPENWEBHANDS_RECORD", contracts.Env("RECORD"), &c.Record); err != nil {
		return err
	}
	if v := os.Getenv("OPENWEBHANDS_BROWSER_ARGS"); v != "" {
		c.BrowserArgs = strings.Fields(v)
	}
	if v := os.Getenv("OPENWEBHANDS_BROWSER_ARGS"); v != "" {
		c.BrowserArgs = strings.Fields(v)
	}
	if v := os.Getenv("BROWSER_PROFILE"); v != "" {
		c.Profile = v
	}
	if v := contracts.Env("EXTENSIONS"); v != "" {
		// Comma-separated. A path may not contain a comma, so a plain split is
		// enough and quoting rules would be inventing syntax nobody asked for.
		for _, e := range strings.Split(v, ",") {
			if e = strings.TrimSpace(e); e != "" {
				c.Extensions = append(c.Extensions, e)
			}
		}
	}
	if v := os.Getenv("PROXY_URL"); v != "" {
		c.Proxy = v
	}
	if v := os.Getenv("USER_AGENT"); v != "" {
		c.UserAgent = v
	}
	return nil
}

func loadConfig(path string) (Config, error) {
	cfg := defaults()
	useDefaultPath := path == ""
	if path == "" {
		path = "config.yaml"
	}
	if err := cfg.applyFile(path); err != nil && !(useDefaultPath && os.IsNotExist(err)) {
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
	if cfg.BrowserMode != "chrome" {
		return fmt.Errorf("unsupported browser_mode %q (currently supported: chrome)", cfg.BrowserMode)
	}
	if cfg.Mode != "launch" && cfg.Mode != "attach" {
		return fmt.Errorf("invalid mode %q (use launch or attach)", cfg.Mode)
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
