# Provider Grafana

`provider-grafana` is a [Crossplane](https://crossplane.io/) provider that is built using [Upjet](https://github.com/upbound/upjet) code generation tools and exposes XRM-conformant managed resources for the Grafana API.

## Support

Grafana Labs uses this open source provider in production. We welcome bug reports and feature requests through [GitHub issues](https://github.com/grafana/crossplane-provider-grafana/issues), but we can’t guarantee a response or a fix. We don’t offer customer support or an SLA for the provider and have no current plans to change that.

## Getting Started

Install the provider by using the following command after changing the image tag to the [latest release](https://marketplace.upbound.io/providers/grafana/provider-grafana):

```
up ctp provider install xpkg.upbound.io/grafana/provider-grafana:v2.2.0
```

Alternatively, you can use declarative installation:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-grafana
spec:
  package: xpkg.upbound.io/grafana/provider-grafana:v2.2.0
```

You can optionally customize the provider's runtime configuration using a [DeploymentRuntimeConfig](https://docs.crossplane.io/latest/packages/providers/#runtime-configuration) if you need to modify pod settings, add arguments, or configure resource limits.

You can see the API reference [here](https://marketplace.upbound.io/providers/grafana/provider-grafana).

For information on configuring provider credentials and ProviderConfig secret fields, see the [ProviderConfig Secret Fields documentation](https://github.com/grafana/crossplane-provider-grafana/blob/main/docs/providerconfig-secret-fields.md).

## Signature Verification

Published packages are cryptographically signed. See [signature verification](https://github.com/grafana/crossplane-provider-grafana/blob/main/docs/signature-verification.md) for verification instructions.

## Contributing

See [contributing](https://github.com/grafana/crossplane-provider-grafana/blob/main/docs/contributing.md) for development setup and contribution guidelines.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please open an [issue](https://github.com/grafana/crossplane-provider-grafana/issues).

Note that most resource logic lives in the upstream [Terraform provider for Grafana](https://github.com/grafana/terraform-provider-grafana). If the issue is related to resource behavior rather than Crossplane-specific functionality, it may need to be reported there instead.
