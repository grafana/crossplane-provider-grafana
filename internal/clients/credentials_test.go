package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	grafanaProvider "github.com/grafana/terraform-provider-grafana/v5/pkg/provider"
	terraformSDK "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	cv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/apis/cluster/v1beta1"
	nv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/apis/namespaced/v1beta1"
)

const (
	legacyProviderConfig  = "legacy ProviderConfig"
	clusterProviderConfig = "ClusterProviderConfig"
	namespacedConfig      = "ProviderConfig"
)

var providerConfigKinds = []string{legacyProviderConfig, clusterProviderConfig, namespacedConfig}

// setupInjectedIdentity points the token path at a temporary file holding
// token, and allows allowedURLs to receive it.
func setupInjectedIdentity(t *testing.T, token string, allowedURLs ...string) {
	t.Helper()
	oldPath, oldURLs := injectedIdentityTokenPath, injectedIdentityAllowedURLs
	t.Cleanup(func() { injectedIdentityTokenPath, injectedIdentityAllowedURLs = oldPath, oldURLs })

	injectedIdentityTokenPath = filepath.Join(t.TempDir(), "token")
	writeToken(t, token)
	if err := SetInjectedIdentityAllowedURLs(allowedURLs); err != nil {
		t.Fatal(err)
	}
}

func writeToken(t *testing.T, token string) {
	t.Helper()
	if err := os.WriteFile(injectedIdentityTokenPath, []byte(token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// injectedIdentityManaged returns a managed resource whose ProviderConfig of
// the given kind uses InjectedIdentity. A non-nil stackSecret is referenced by
// the ProviderConfig's stackSecretRef.
func injectedIdentityManaged(t *testing.T, kind, url, oncallURL string, stackSecret map[string][]byte) (ctrlclient.Client, resource.Managed) {
	t.Helper()
	var ref *xpv2.SecretReference
	if stackSecret != nil {
		ref = &xpv2.SecretReference{Name: "stack", Namespace: "default"}
	}

	var pc ctrlclient.Object
	var mg resource.Managed
	switch kind {
	case legacyProviderConfig:
		c := createLegacyProviderConfig(t, nil, nil)
		c.Spec.URL, c.Spec.OnCallURL, c.Spec.StackSecretRef = url, oncallURL, ref
		c.Spec.Credentials = cv1beta1.ProviderCredentials{Source: xpv2.CredentialsSourceInjectedIdentity}
		pc, mg = c, createLegacyManaged(t)
	case clusterProviderConfig:
		c := createClusterProviderConfig(t, nil, nil)
		c.Spec.URL, c.Spec.OnCallURL, c.Spec.StackSecretRef = url, oncallURL, ref
		c.Spec.Credentials = nv1beta1.ProviderCredentials{Source: xpv2.CredentialsSourceInjectedIdentity}
		pc, mg = c, createModernManaged(t, "ClusterProviderConfig")
	case namespacedConfig:
		c := createNamespacedProviderConfig(t, nil, nil)
		c.Spec.URL, c.Spec.OnCallURL, c.Spec.StackSecretRef = url, oncallURL, ref
		c.Spec.Credentials = nv1beta1.ProviderCredentials{Source: xpv2.CredentialsSourceInjectedIdentity}
		pc, mg = c, createModernManaged(t, "ProviderConfig")
	default:
		t.Fatalf("unknown ProviderConfig kind %q", kind)
	}

	c := fake.NewClientBuilder().
		WithScheme(createScheme(t)).
		WithObjects(pc, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "stack", Namespace: "default"},
			Data:       stackSecret,
		}).
		WithStatusSubresource(pc).
		Build()
	return c, mg
}

// connect returns the Terraform configuration and the configured Terraform
// provider metadata, as built for managed resources or, if observed is set, for
// observed resources.
func connect(t *testing.T, c ctrlclient.Client, mg resource.Managed, observed bool) (map[string]any, any, error) {
	t.Helper()
	ctx := context.Background()
	if !observed {
		setup, err := TerraformSetupBuilder()(ctx, c, mg)
		return setup.Configuration, setup.Meta, err
	}

	cfg, creds, err := ExtractModernConfig(ctx, c, mg.(resource.ModernManaged))
	if err != nil {
		return nil, nil, err
	}
	// Mirrors the generated connectFn of the observed controllers.
	tfConfig := BuildTFConfig(cfg, creds)
	p := grafanaProvider.Provider("crossplane")
	if diags := p.Configure(ctx, terraformSDK.NewResourceConfigRaw(tfConfig)); diags.HasError() {
		t.Fatalf("cannot configure provider: %v", diags)
	}
	return tfConfig, p.Meta(), nil
}

// forEachConnectPath runs fn for every ProviderConfig kind, for managed and
// observed resources. Observed resources are always namespaced.
func forEachConnectPath(t *testing.T, fn func(t *testing.T, kind string, observed bool)) {
	t.Helper()
	for _, kind := range providerConfigKinds {
		t.Run("managed/"+kind, func(t *testing.T) { fn(t, kind, false) })
		if kind != legacyProviderConfig {
			t.Run("observed/"+kind, func(t *testing.T) { fn(t, kind, true) })
		}
	}
}

// readDataSource makes the configured Terraform provider send a request. The
// outcome does not matter: tests only look at what the servers received.
func readDataSource(t *testing.T, name string, attrs map[string]any, meta any) {
	t.Helper()
	ds, ok := grafanaProvider.Provider("crossplane").DataSourcesMap[name]
	if !ok {
		t.Fatalf("Terraform provider has no data source %q", name)
	}
	d := ds.TestResourceData()
	for k, v := range attrs {
		if err := d.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	_ = ds.ReadContext(context.Background(), d, meta)
}

// authRecorder is an HTTPS server that records Authorization headers.
type authRecorder struct {
	*httptest.Server
	mu   sync.Mutex
	auth []string
}

func newAuthRecorder(t *testing.T, body string) *authRecorder {
	t.Helper()
	r := &authRecorder{}
	r.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.auth = append(r.auth, req.Header.Get("Authorization"))
		r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(r.Close)
	return r
}

// take returns the recorded headers and resets the recorder.
func (r *authRecorder) take() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	auth := r.auth
	r.auth = nil
	return auth
}

func TestInjectedIdentityPicksUpRotatedToken(t *testing.T) {
	t.Setenv("GRAFANA_INSECURE_SKIP_VERIFY", "true")

	forEachConnectPath(t, func(t *testing.T, kind string, observed bool) {
		grafana := newAuthRecorder(t, `{}`)
		setupInjectedIdentity(t, "", grafana.URL)
		c, mg := injectedIdentityManaged(t, kind, grafana.URL, "", nil)

		for _, token := range []string{"first-token", "rotated-token"} {
			writeToken(t, token)
			_, meta, err := connect(t, c, mg, observed)
			if err != nil {
				t.Fatal(err)
			}
			readDataSource(t, "grafana_organization_preferences", nil, meta)
			if diff := cmp.Diff([]string{"Bearer " + token}, grafana.take()); diff != "" {
				t.Errorf("Authorization headers mismatch (-want +got):\n%s", diff)
			}
		}
	})
}

// The Terraform provider looks up the OnCall URL in Grafana's plugin settings
// when none is configured. That URL is not in the allowlist, so the token must
// not be sent there.
func TestInjectedIdentityNotSentToDiscoveredOnCall(t *testing.T) {
	t.Setenv("GRAFANA_INSECURE_SKIP_VERIFY", "true")

	forEachConnectPath(t, func(t *testing.T, kind string, observed bool) {
		oncall := newAuthRecorder(t, `{"results":[{"id":"1","name":"test"}]}`)
		grafana := newAuthRecorder(t, `{"jsonData":{"onCallApiUrl":"`+oncall.URL+`"}}`)
		setupInjectedIdentity(t, "secret-token", grafana.URL)
		c, mg := injectedIdentityManaged(t, kind, grafana.URL, "", nil)

		_, meta, err := connect(t, c, mg, observed)
		if err != nil {
			t.Fatal(err)
		}
		readDataSource(t, "grafana_oncall_team", map[string]any{"name": "test"}, meta)

		got := oncall.take()
		if len(got) == 0 {
			t.Fatal("expected a request to the discovered OnCall URL")
		}
		for _, auth := range got {
			if strings.Contains(auth, "secret-token") {
				t.Errorf("injected identity token was sent to OnCall")
			}
		}
	})
}

func TestInjectedIdentityURLs(t *testing.T) {
	const allowed = "https://grafana.example.com"
	const allowedSubpath = "https://example.com/grafana"

	cases := map[string]struct {
		url         string
		oncallURL   string
		stackSecret map[string][]byte
		disabled    bool
		wantURL     string
		wantErr     string
	}{
		"Allowed":                     {url: allowed, wantURL: allowed},
		"AllowedTrailingSlash":        {url: allowed + "/", wantURL: allowed + "/"},
		"AllowedSubpath":              {url: allowedSubpath, wantURL: allowedSubpath},
		"AllowedSubpathTrailingSlash": {url: allowedSubpath + "/", wantURL: allowedSubpath + "/"},
		"AllowedFromStackSecret": {
			stackSecret: map[string][]byte{"url": []byte(allowed), "auth": []byte("other")},
			wantURL:     allowed,
		},
		"SpecOverridesStackSecret": {
			url:         allowed,
			stackSecret: map[string][]byte{"url": []byte("https://evil.example.com")},
			wantURL:     allowed,
		},

		"NoAllowlist":     {url: allowed, disabled: true, wantErr: "may not receive"},
		"MissingURL":      {wantErr: errInjectedIdentityNoURL},
		"OtherHost":       {url: "https://evil.example.com", wantErr: "may not receive"},
		"HTTP":            {url: "http://grafana.example.com", wantErr: "may not receive"},
		"HostSuffix":      {url: allowed + ".evil.com", wantErr: "may not receive"},
		"UserInfo":        {url: allowed + "@evil.com", wantErr: "may not receive"},
		"OtherPort":       {url: allowed + ":8443", wantErr: "may not receive"},
		"UnlistedSubpath": {url: allowed + "/other", wantErr: "may not receive"},
		"SubpathParent":   {url: "https://example.com", wantErr: "may not receive"},
		"SubpathSibling":  {url: "https://example.com/grafana-evil", wantErr: "may not receive"},
		"SubpathEscape":   {url: allowedSubpath + "/../evil", wantErr: "may not receive"},
		"DisallowedFromStackSecret": {
			stackSecret: map[string][]byte{"url": []byte("https://evil.example.com")},
			wantErr:     "may not receive",
		},
		"SpecOverridesAllowedStackSecret": {
			url:         "https://evil.example.com",
			stackSecret: map[string][]byte{"url": []byte(allowed)},
			wantErr:     "may not receive",
		},
		"OnCallURL": {url: allowed, oncallURL: allowed, wantErr: errInjectedIdentityOnCall},
		"OnCallURLFromStackSecret": {
			url:         allowed,
			stackSecret: map[string][]byte{"oncall_api_url": []byte("https://evil.example.com")},
			wantErr:     errInjectedIdentityOnCall,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// The Terraform provider must not fall back to this URL.
			t.Setenv("GRAFANA_URL", "https://evil.example.com")

			forEachConnectPath(t, func(t *testing.T, kind string, observed bool) {
				allowlist := []string{allowed, allowedSubpath + "/"}
				if tc.disabled {
					allowlist = nil
				}
				setupInjectedIdentity(t, "secret-token", allowlist...)
				c, mg := injectedIdentityManaged(t, kind, tc.url, tc.oncallURL, tc.stackSecret)

				got, _, err := connect(t, c, mg, observed)
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				want := map[string]any{
					"url":                 tc.wantURL,
					"auth":                "secret-token",
					"oncall_access_token": injectedIdentityOnCallToken,
				}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("configuration mismatch (-want +got):\n%s", diff)
				}
			})
		})
	}
}

func TestInjectedIdentityTokenFile(t *testing.T) {
	const url = "https://grafana.example.com"

	t.Run("Missing", func(t *testing.T) {
		setupInjectedIdentity(t, "", url)
		if err := os.Remove(injectedIdentityTokenPath); err != nil {
			t.Fatal(err)
		}
		c, mg := injectedIdentityManaged(t, namespacedConfig, url, "", nil)
		if _, _, err := connect(t, c, mg, false); err == nil || !strings.Contains(err.Error(), errReadInjectedIdentity) {
			t.Fatalf("want error containing %q, got %v", errReadInjectedIdentity, err)
		}
	})

	t.Run("Empty", func(t *testing.T) {
		setupInjectedIdentity(t, "", url)
		c, mg := injectedIdentityManaged(t, namespacedConfig, url, "", nil)
		if _, _, err := connect(t, c, mg, false); err == nil || !strings.Contains(err.Error(), errEmptyInjectedIdentity) {
			t.Fatalf("want error containing %q, got %v", errEmptyInjectedIdentity, err)
		}
	})
}

func TestSetInjectedIdentityAllowedURLsRejectsInvalid(t *testing.T) {
	for _, u := range []string{
		"",
		"grafana.example.com",
		"http://grafana.example.com",
		"https://",
		"https://user:pass@grafana.example.com",
		"https://grafana.example.com?a=b",
		"https://grafana.example.com#a",
		"https://grafana example.com",
	} {
		t.Run(u, func(t *testing.T) {
			setupInjectedIdentity(t, "")
			err := SetInjectedIdentityAllowedURLs([]string{u})
			if err == nil {
				t.Fatalf("want error for %q", u)
			}
			if strings.Contains(err.Error(), "pass") {
				t.Errorf("error leaks the password: %v", err)
			}
		})
	}
}
