// Package config loads the server's configuration from environment variables
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// The AI providers that can read receipts
const (
	AIProviderAnthropic = "anthropic"
	AIProviderOpenAI    = "openai"
)

// Config is every option, each read from the environment variable in its env tag or from the file named by that variable with a _FILE suffix
type Config struct {
	// DataDir holds the SQLite database and the receipt files
	DataDir string `env:"DATA_DIR" default:"data"`
	Port    int    `env:"PORT" default:"8090"`

	LogLevel slog.Level `env:"LOG_LEVEL" default:"info"`
	LogJSON  bool       `env:"LOG_JSON"`

	// EntraTenantID is the directory (tenant) ID of the app registration people sign in with, which has to be the GUID and not a domain name
	EntraTenantID string `env:"ENTRA_TENANT_ID"`
	EntraClientID string `env:"ENTRA_CLIENT_ID"`
	// EntraAuthority is the issuer of the tenant's v2 tokens, which only development and tests point at their own
	EntraAuthority string `env:"ENTRA_AUTHORITY"`
	// GraphURL is the origin of Microsoft Graph, where the browser gets the profile picture, and which only development and tests point at their own
	GraphURL string `env:"GRAPH_URL" default:"https://graph.microsoft.com"`

	// AIProvider reads the receipts, and nobody does while it is empty
	AIProvider string `env:"AI_PROVIDER"`
	// AIBaseURL is the root of the provider's API, which only the Claude API has a default for
	AIBaseURL string `env:"AI_BASE_URL"`
	AIModel   string `env:"AI_MODEL"`
	AIAPIKey  string `env:"AI_API_KEY"`

	// BexioClientID is the app in bexio that finance connects Spesr with, and no customers are synced while it is empty
	BexioClientID     string `env:"BEXIO_CLIENT_ID"`
	BexioClientSecret string `env:"BEXIO_CLIENT_SECRET"`
	// BexioContactGroupID is the group of the contacts that are customers, since bexio also has suppliers and others as contacts
	BexioContactGroupID int `env:"BEXIO_CONTACT_GROUP_ID"`
	// BexioAuthority and BexioURL are bexio's sign-in and API, which only development and tests point at their own
	BexioAuthority string `env:"BEXIO_AUTHORITY" default:"https://auth.bexio.com/realms/bexio"`
	BexioURL       string `env:"BEXIO_URL" default:"https://api.bexio.com"`

	// RatesURL is the daily exchange rate feed of the Swiss customs office, which only development and tests point at their own
	RatesURL string `env:"RATES_URL" default:"https://www.backend-rates.bazg.admin.ch/api/xmldaily"`
}

// Load reads the configuration from the process environment
// An empty variable counts as unset, so a Compose file passing through an unset variable keeps the default
func Load() (*Config, error) {
	cfg := &Config{}
	v := reflect.ValueOf(cfg).Elem()
	for i := range v.NumField() {
		field := v.Type().Field(i)
		name := field.Tag.Get("env")
		value, file := os.Getenv(name), os.Getenv(name+"_FILE")

		// A secret can come from a file, which is how Docker and Kubernetes hand them out
		switch {
		case value != "" && file != "":
			return nil, fmt.Errorf("set either %s or %s_FILE, not both", name, name)
		case file != "":
			// #nosec G304 G703 -- reading the operator-configured _FILE path is the purpose of this option
			content, err := os.ReadFile(file)
			if err != nil {
				return nil, fmt.Errorf("failed to read %s_FILE: %w", name, err)
			}
			value = strings.TrimSpace(string(content))
		case value == "":
			value = field.Tag.Get("default")
		}

		err := set(v.Field(i), value)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}

	err := cfg.validate()
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// set parses a value written the way an environment variable is
func set(v reflect.Value, raw string) error {
	if raw == "" {
		return nil
	}
	if level, ok := v.Addr().Interface().(*slog.Level); ok {
		return level.UnmarshalText([]byte(raw))
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("invalid boolean %q, use true or false", raw)
		}
		v.SetBool(b)
	case reflect.Int:
		n, err := strconv.Atoi(raw)
		if err != nil {
			return fmt.Errorf("invalid whole number %q", raw)
		}
		v.SetInt(int64(n))
	default:
		// A new option of another type is a programming error the unit tests catch
		panic(fmt.Sprintf("unsupported option type %s", v.Type()))
	}
	return nil
}

// tenantGUID matches the GUID form of a tenant ID, since the issuer of Entra's tokens always names the GUID
var tenantGUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// validate fills in derived defaults and rejects inconsistent combinations
func (c *Config) validate() error {
	c.EntraTenantID = strings.ToLower(c.EntraTenantID)
	switch {
	case !tenantGUID.MatchString(c.EntraTenantID):
		return errors.New("ENTRA_TENANT_ID must be the tenant's GUID, since people sign in with Entra ID")
	case c.EntraClientID == "":
		return errors.New("ENTRA_CLIENT_ID is required, since people sign in with Entra ID")
	}
	if c.EntraAuthority == "" {
		c.EntraAuthority = "https://login.microsoftonline.com/" + c.EntraTenantID + "/v2.0"
	}

	// The page's Content Security Policy allows the authority's origin, so it has to have one
	authority, err := url.Parse(c.EntraAuthority)
	if err != nil || authority.Scheme == "" || authority.Host == "" {
		return fmt.Errorf("ENTRA_AUTHORITY must be an absolute URL, got %q", c.EntraAuthority)
	}

	switch c.AIProvider {
	case "":
	case AIProviderAnthropic:
		if c.AIModel == "" {
			c.AIModel = "claude-opus-5-6"
		}
	case AIProviderOpenAI:
		if c.AIBaseURL == "" || c.AIModel == "" {
			return errors.New("AI_PROVIDER openai needs AI_BASE_URL and AI_MODEL")
		}
	default:
		return fmt.Errorf("unknown AI_PROVIDER %q, use anthropic or openai", c.AIProvider)
	}
	if c.AIProvider != "" && c.AIAPIKey == "" {
		return errors.New("AI_PROVIDER needs AI_API_KEY")
	}
	if c.BexioClientID != "" && (c.BexioClientSecret == "" || c.BexioContactGroupID == 0) {
		return errors.New("BEXIO_CLIENT_ID needs BEXIO_CLIENT_SECRET and BEXIO_CONTACT_GROUP_ID")
	}
	return nil
}
