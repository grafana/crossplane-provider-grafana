package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	errReadInjectedIdentity   = "cannot read injected identity token"
	errEmptyInjectedIdentity  = "injected identity token file is empty"
	errInjectedIdentityNoURL  = "credentials source InjectedIdentity requires a Grafana URL"
	errInjectedIdentityOnCall = "credentials source InjectedIdentity does not support an OnCall URL"

	// injectedIdentityOnCallToken is a placeholder, not a credential. Without a
	// dedicated OnCall token the Terraform provider sends "auth" to the OnCall
	// backend, whose URL it may discover from Grafana plugin settings and which
	// is therefore never checked against the allowlist.
	injectedIdentityOnCallToken = "oncall-is-not-supported-with-injected-identity" //nolint:gosec // Not a credential.
)

// injectedIdentityTokenPath is deliberately not configurable from a
// ProviderConfig: its author could otherwise have any file readable by the
// provider sent as a bearer token. It is a variable only so tests can replace it.
var injectedIdentityTokenPath = "/var/run/secrets/grafana/token"

// injectedIdentityAllowedURLs lists the Grafana URLs that may receive the token.
var injectedIdentityAllowedURLs []string

// SetInjectedIdentityAllowedURLs sets the Grafana URLs that the injected
// identity token may be sent to. The token belongs to the provider pod and is
// shared by every ProviderConfig, so the operator of the provider, not the
// author of a ProviderConfig, decides who receives it. An empty list disables
// the InjectedIdentity source. Call it before starting any controller.
func SetInjectedIdentityAllowedURLs(urls []string) error {
	allowed := make([]string, 0, len(urls))
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil {
			return errors.Wrap(err, "invalid injected identity URL")
		}
		if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("invalid injected identity URL %q: must be an https URL without user info, query or fragment", u.Redacted())
		}
		allowed = append(allowed, trimTrailingSlashes(raw))
	}
	injectedIdentityAllowedURLs = allowed
	return nil
}

// extractCredentials returns the credential map for cfg, including any keys
// merged from its stack secret.
func extractCredentials(ctx context.Context, c client.Client, cfg *Config) (map[string]string, error) {
	if cfg.Credentials.Source == xpv2.CredentialsSourceInjectedIdentity {
		creds, err := extractInjectedIdentity(ctx, c, cfg)
		return creds, errors.Wrap(err, errExtractCredentials)
	}

	data, err := resource.CommonCredentialExtractor(ctx, cfg.Credentials.Source, c, cfg.Credentials.CommonCredentialSelectors)
	if err != nil {
		return nil, errors.Wrap(err, errExtractCredentials)
	}
	creds := map[string]string{}
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, errors.Wrap(err, errUnmarshalCredentials)
	}
	if err := mergeStackSecret(ctx, c, cfg, creds); err != nil {
		return nil, err
	}
	return creds, nil
}

// extractInjectedIdentity returns credentials that authenticate to Grafana with
// the provider's own service account token.
func extractInjectedIdentity(ctx context.Context, c client.Client, cfg *Config) (map[string]string, error) {
	creds := map[string]string{}
	if err := mergeStackSecret(ctx, c, cfg, creds); err != nil {
		return nil, err
	}

	// Check the configuration the Terraform provider will actually receive,
	// after the stack secret and the ProviderConfig overrides are applied.
	if err := checkInjectedIdentityConfig(BuildTFConfig(cfg, creds)); err != nil {
		return nil, err
	}

	token, err := readInjectedIdentityToken()
	if err != nil {
		return nil, err
	}
	creds["auth"] = token
	creds["oncall_access_token"] = injectedIdentityOnCallToken
	return creds, nil
}

func checkInjectedIdentityConfig(tfConfig map[string]any) error {
	// An empty URL must not reach the Terraform provider, which would fall back
	// to the GRAFANA_URL environment variable.
	u, _ := tfConfig["url"].(string)
	if u == "" {
		return errors.New(errInjectedIdentityNoURL)
	}
	if !slices.Contains(injectedIdentityAllowedURLs, trimTrailingSlashes(u)) {
		return fmt.Errorf("URL %q may not receive the injected identity token: it must match one of the provider's --injected-identity-allowed-url flags", u)
	}
	if oncallURL, _ := tfConfig["oncall_url"].(string); oncallURL != "" {
		return errors.New(errInjectedIdentityOnCall)
	}
	return nil
}

// readInjectedIdentityToken reads the token from disk on every call, because
// the kubelet replaces the file before the token expires.
func readInjectedIdentityToken() (string, error) {
	data, err := os.ReadFile(injectedIdentityTokenPath)
	if err != nil {
		return "", errors.Wrap(err, errReadInjectedIdentity)
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", errors.New(errEmptyInjectedIdentity)
	}
	return token, nil
}

// trimTrailingSlashes is the only normalization applied before URLs are
// compared, which leaves no room for URL parsing differences to be exploited.
func trimTrailingSlashes(u string) string {
	return strings.TrimRight(u, "/")
}
