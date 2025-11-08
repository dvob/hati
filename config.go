package main

import (
	"flag"
	"fmt"
	"log/slog"
)

type Config struct {
	ListenAddress string `json:"listen_address"`
	LogLevel      slog.Level

	JWKSURL string `json:"jwks_url"`

	HarborURL         string `json:"harbor_url"`
	HarborUser        string `json:"harbor_user"`
	HarborPassword    string `json:"harbor_password"`
	SkipAudienceCheck bool   `json:"skip_audience_check"`
	Audience          string `json:"audience"`

	// Authorizers
	CELRule string `json:"cel_rule"`
	CELFile string `json:"cel_file"`

	JSRule string `json:"js_rule"`
	JSFile string `json:"js_file"`
}

func (c *Config) Validate() error {

	if c.JWKSURL == "" {
		return fmt.Errorf("jwks-url is required")
	}

	if c.HarborURL == "" {
		return fmt.Errorf("harbor-url is required")
	}
	if c.HarborUser == "" {
		return fmt.Errorf("harbor-user is required")
	}
	if c.HarborPassword == "" {
		return fmt.Errorf("harbor-password is required")
	}

	if c.ListenAddress == "" {
		return fmt.Errorf("listen-address is required")
	}

	if !c.SkipAudienceCheck && c.Audience == "" {
		return fmt.Errorf("audience not configured. either set audience or disable audience check")
	}

	return nil
}

func NewDefaultConfig() *Config {
	return &Config{}
}

func (c *Config) RegisterFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.ListenAddress, "listen-address", ":8080", "Listen address of the server")
	fs.StringVar(&c.JWKSURL, "jwks-url", c.JWKSURL, "Issuer URL of the IDP")
	fs.StringVar(&c.HarborURL, "harbor-url", c.HarborURL, "Harbor URL")
	fs.StringVar(&c.HarborUser, "harbor-user", c.HarborUser, "Harbor username")
	fs.StringVar(&c.HarborPassword, "harbor-password", c.HarborPassword, "Harbor password")
	fs.BoolVar(&c.SkipAudienceCheck, "skip-audience-check", c.SkipAudienceCheck, "Do not check audience in JWT tokens")
	fs.StringVar(&c.Audience, "audience", c.Audience, "Expected audience")
	flag.TextVar(&c.LogLevel, "log-level", &c.LogLevel, "log level (DEBUG, INFO, WARN, ERROR)")

	// Authorizer flags
	fs.StringVar(&c.CELRule, "cel-rule", c.CELRule, "CEL expression for authorization (e.g. 'claims.sub == \"user@example.com\"')")
	fs.StringVar(&c.CELFile, "cel-file", c.CELFile, "Path to file containing CEL expression for authorization")
	fs.StringVar(&c.JSRule, "js-rule", c.JSRule, "JavaScript code for authorization")
	fs.StringVar(&c.JSFile, "js-file", c.JSFile, "Path to file containing JavaScript code for authorization")
}
