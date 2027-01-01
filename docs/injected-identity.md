# Injected Identity

With `credentials.source: InjectedIdentity`, the provider authenticates to a
self-hosted Grafana with its own Kubernetes service account token. Grafana
verifies the token against the cluster's public keys, so no long-lived Grafana
credential has to be stored in a Secret.

The kubelet writes the token to a file in the provider pod and replaces it
before it expires. The provider reads the file each time it connects, so a
rotated token is used without a restart.

## Security model

**The identity is shared.** The token belongs to the provider pod, not to a
ProviderConfig. Anyone who can create a ProviderConfig and a managed resource
that uses it can act on an allowed Grafana with the role that Grafana gives the
provider. This includes namespaced ProviderConfigs. Use Kubernetes RBAC or an
admission policy to restrict who can create ProviderConfigs with this source,
and give the provider the least privileged Grafana role that works.

**The operator decides where the token is sent.** A bearer token can be replayed
by whoever receives it, so the provider only sends it to URLs passed with the
`--injected-identity-allowed-url` flag. Repeat the flag for multiple URLs.

- Without the flag, `InjectedIdentity` is disabled.
- URLs must use HTTPS.
- URLs must match exactly, except for trailing slashes. There are no wildcards
  or prefix matches: for a Grafana served from a subpath, include the subpath.
- The URL is checked after `stackSecretRef` and the ProviderConfig fields are
  merged.

**Always restrict the claims that Grafana accepts.** Without `expect_claims`,
Grafana accepts a token from any service account in the cluster.

## Limitations

- OnCall resources are not supported. A ProviderConfig that sets an OnCall URL
  is rejected, and the token is never sent to an OnCall backend.
- The token file path is fixed to `/var/run/secrets/grafana/token`.

## Setup

The examples assume that the provider runs in `crossplane-system`, and that
Grafana runs in the same cluster and is served at `https://grafana.example.com`.
They were tested with Grafana 12.3.0.

### 1. Mount the token and allow the Grafana URL

Set the service account name explicitly. Crossplane otherwise generates a name
that Grafana can't be configured to expect.

```yaml
apiVersion: pkg.crossplane.io/v1beta1
kind: DeploymentRuntimeConfig
metadata:
  name: provider-grafana
spec:
  serviceAccountTemplate:
    metadata:
      name: provider-grafana
  deploymentTemplate:
    spec:
      selector: {}
      template:
        spec:
          containers:
            - name: package-runtime
              args:
                - --injected-identity-allowed-url=https://grafana.example.com
              volumeMounts:
                - name: grafana-token
                  mountPath: /var/run/secrets/grafana
                  readOnly: true
          volumes:
            - name: grafana-token
              projected:
                sources:
                  - serviceAccountToken:
                      path: token
                      audience: grafana
                      expirationSeconds: 3600
```

Reference it from the Provider with
`spec.runtimeConfigRef.name: provider-grafana`.

If the certificate of Grafana is signed by a private CA, also mount a PEM bundle
with that CA in the `package-runtime` container, and set the `SSL_CERT_FILE`
environment variable to its path. The bundle replaces the system's CA
certificates, so include any public CAs that the provider still needs.

### 2. Configure Grafana to accept the token

Look up the issuer of the cluster's service account tokens:

```console
kubectl get --raw /.well-known/openid-configuration | jq -r .issuer
```

Use it as `iss` in the Grafana configuration:

```ini
[auth.jwt]
enabled = true
header_name = Authorization

# Public keys of the cluster, read with the service account of the Grafana pod.
jwk_set_url = https://kubernetes.default.svc/openid/v1/jwks
jwk_set_bearer_token_file = /var/run/secrets/kubernetes.io/serviceaccount/token
tls_client_ca = /var/run/secrets/kubernetes.io/serviceaccount/ca.crt

# Only accept tokens of the provider's service account that were issued for Grafana.
expect_claims = {"iss": "https://kubernetes.default.svc.cluster.local", "aud": "grafana", "sub": "system:serviceaccount:crossplane-system:provider-grafana"}

# Create a Grafana user for the provider, and give it a role.
username_claim = sub
auto_sign_up = true
role_attribute_path = sub == 'system:serviceaccount:crossplane-system:provider-grafana' && 'Admin'
role_attribute_strict = true
```

`aud` must match the `audience` of the projected volume, and `sub` must match the
namespace and name of the provider's service account.

If Grafana runs outside the cluster, it needs to reach the cluster's JWKS
endpoint, or a copy of the keys in `jwk_set_file`.

### 3. Create a ProviderConfig

```yaml
apiVersion: grafana.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: grafana
spec:
  url: https://grafana.example.com
  credentials:
    source: InjectedIdentity
```

The namespaced `ProviderConfig`, and the cluster-scoped `ProviderConfig` in
`grafana.crossplane.io/v1beta1`, accept the same fields.
