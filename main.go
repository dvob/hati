package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/coreos/go-oidc"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg := NewDefaultConfig()
	cfg.RegisterFlags(flag.CommandLine)

	err := readFlagsFromEnv(flag.CommandLine, "HATI_")
	if err != nil {
		return err
	}

	flag.Usage = func() {
		flag.CommandLine.PrintDefaults()
		fmt.Fprintf(flag.CommandLine.Output(), `
Flags can also be set using environment variables with the prefix HATI_.
For example -harbor-url becomes HATI_HARBOR_URL.

Usage: %s [flags]
`, os.Args[0])
	}

	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel})))

	err = cfg.Validate()
	if err != nil {
		return err
	}

	authorizer, err := newAuthorizerFromConfig(cfg)
	if err != nil {
		return fmt.Errorf("failed to setup authorizer: %w", err)
	}

	harborClient, err := newHarborClient(cfg.HarborURL, cfg.HarborUser, cfg.HarborPassword)
	if err != nil {
		return fmt.Errorf("failed to setup harbor client: %w", err)
	}

	keySet := oidc.NewRemoteKeySet(context.Background(), cfg.JWKSURL)
	oidcConfig := &oidc.Config{
		ClientID:          cfg.Audience,
		SkipClientIDCheck: cfg.SkipAudienceCheck,
		// https://security.stackexchange.com/questions/280900/jwt-why-is-issuer-important
		SkipIssuerCheck: true,
	}

	verifier := oidc.NewVerifier("", keySet, oidcConfig)

	tokenIssuerHandler := newTokenIssuerHandler(verifier, harborClient, authorizer)

	slog.Info("starting hati", "addr", cfg.ListenAddress)
	return http.ListenAndServe(cfg.ListenAddress, tokenIssuerHandler)
}

func newAuthorizerFromConfig(c *Config) (Authorizer, error) {
	authorizers := []Authorizer{}
	if c.CELRule != "" {
		celAuthorizer, err := newCELAuthorizer(c.CELRule)
		if err != nil {
			return nil, err
		}
		authorizers = append(authorizers, celAuthorizer)
	}
	if c.CELFile != "" {
		celRule, err := os.ReadFile(c.CELFile)
		if err != nil {
			return nil, err
		}
		celAuthorizer, err := newCELAuthorizer(string(celRule))
		if err != nil {
			return nil, err
		}
		authorizers = append(authorizers, celAuthorizer)
	}

	if c.JSRule != "" {
		jsAuthorizer, err := newJSAuthorizer(c.JSRule)
		if err != nil {
			return nil, err
		}
		authorizers = append(authorizers, jsAuthorizer)
	}
	if c.JSFile != "" {
		jsRule, err := os.ReadFile(c.JSFile)
		if err != nil {
			return nil, err
		}
		jsAuthorizer, err := newJSAuthorizer(string(jsRule))
		if err != nil {
			return nil, err
		}
		authorizers = append(authorizers, jsAuthorizer)
	}

	if len(authorizers) == 0 {
		return nil, fmt.Errorf("no authorizer configured. specify -cel-file, -cel-rule, -js-file or -js-rule.")
	}

	return NewAuthorizerChain(authorizers), nil
}

func readFlagsFromEnv(fs *flag.FlagSet, prefix string) error {
	errs := []error{}
	fs.VisitAll(func(f *flag.Flag) {
		envVarName := prefix + f.Name
		envVarName = strings.ReplaceAll(envVarName, "-", "_")
		envVarName = strings.ToUpper(envVarName)
		val, ok := os.LookupEnv(envVarName)
		if !ok {
			return
		}
		err := f.Value.Set(val)
		if err != nil {
			errs = append(errs, fmt.Errorf("invalid value '%s' in %s: %w", val, envVarName, err))
		}
	})
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}
