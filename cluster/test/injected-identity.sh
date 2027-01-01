#!/usr/bin/env bash
set -aeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" &>/dev/null && pwd)
MANIFESTS="${SCRIPT_DIR}/injected-identity"
NAMESPACE=injected-identity
PROVIDER_NAMESPACE=upbound-system
GRAFANA_HOST=grafana.injected-identity.svc
# The token lifetime, plus the clock skew that Grafana tolerates, plus a margin.
ROTATION_WAIT=720

echo "Running injected-identity.sh"

fail() {
	echo "ERROR: $*"
	exit 1
}

provider_pod() {
	${KUBECTL} -n "${PROVIDER_NAMESPACE}" get pod -l pkg.crossplane.io/provider=provider-grafana \
		-o jsonpath='{range .items[*]}{.metadata.uid}/{.status.containerStatuses[0].restartCount}{"\n"}{end}'
}

# grafana_status prints the status code of a Grafana API request that uses a
# token for the given namespace, service account and audience.
grafana_status() {
	local token
	token=$(${KUBECTL} -n "$1" create token "$2" --audience "$3")
	${KUBECTL} -n "${NAMESPACE}" exec deployment/grafana -- \
		curl -sk -o /dev/null -w '%{http_code}' -H "Authorization: Bearer ${token}" https://localhost:3000/grafana/api/user
}

expect_status() {
	local status
	status=$(grafana_status "$2" "$3" "$4")
	[[ "${status}" == "$1" ]] || fail "expected status $1 for $2/$3 with audience $4, got ${status}"
}

echo "Creating a certificate for Grafana..."
TLS_DIR=$(mktemp -d)
trap 'rm -rf "${TLS_DIR}"' EXIT
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj "/CN=${GRAFANA_HOST}" \
	-addext "subjectAltName=DNS:${GRAFANA_HOST}" -keyout "${TLS_DIR}/tls.key" -out "${TLS_DIR}/tls.crt" 2>/dev/null
${KUBECTL} create namespace "${NAMESPACE}" --dry-run=client -o yaml | ${KUBECTL} apply -f -
${KUBECTL} -n "${NAMESPACE}" create secret tls grafana-tls --cert="${TLS_DIR}/tls.crt" --key="${TLS_DIR}/tls.key" \
	--dry-run=client -o yaml | ${KUBECTL} apply -f -
${KUBECTL} -n "${PROVIDER_NAMESPACE}" create configmap grafana-ca --from-file=ca.crt="${TLS_DIR}/tls.crt" \
	--dry-run=client -o yaml | ${KUBECTL} apply -f -

echo "Starting grafana on the cluster..."
${KUBECTL} apply -f "${MANIFESTS}/grafana.yaml"
${KUBECTL} -n "${NAMESPACE}" rollout restart deployment/grafana
${KUBECTL} -n "${NAMESPACE}" rollout status deployment/grafana --timeout=5m

echo "Mounting the token in the provider..."
PROVIDER_IMAGE=$(${KUBECTL} get deploymentruntimeconfig runtimeconfig-provider-grafana \
	-o jsonpath='{.spec.deploymentTemplate.spec.template.spec.containers[0].image}')
sed "s|PROVIDER_IMAGE|${PROVIDER_IMAGE}|" "${MANIFESTS}/runtimeconfig.yaml" | ${KUBECTL} apply -f -
DEPLOYMENT=$(${KUBECTL} -n "${PROVIDER_NAMESPACE}" get deployment -o name | grep provider-grafana)
${KUBECTL} -n "${PROVIDER_NAMESPACE}" wait "${DEPLOYMENT}" --timeout=2m \
	--for=jsonpath='{.spec.template.spec.serviceAccountName}'=provider-grafana
${KUBECTL} -n "${PROVIDER_NAMESPACE}" rollout restart "${DEPLOYMENT}"
${KUBECTL} -n "${PROVIDER_NAMESPACE}" rollout status "${DEPLOYMENT}" --timeout=5m
${KUBECTL} wait provider.pkg provider-grafana --for condition=Healthy --timeout 5m

echo "Checking which tokens Grafana accepts..."
expect_status 200 "${PROVIDER_NAMESPACE}" provider-grafana grafana
expect_status 401 "${PROVIDER_NAMESPACE}" provider-grafana other-audience
expect_status 401 "${NAMESPACE}" default grafana

echo "Checking that resources can be managed and observed..."
${KUBECTL} apply -f "${MANIFESTS}/resources.yaml"
${KUBECTL} wait folder.oss.grafana.crossplane.io/injected-identity --for=condition=Ready --timeout=2m
${KUBECTL} -n "${NAMESPACE}" wait --for=condition=Ready --timeout=2m \
	folder.oss.grafana.m.crossplane.io/clusterproviderconfig \
	folder.oss.grafana.m.crossplane.io/providerconfig \
	folderset.oss.grafana.o.crossplane.io/observed

echo "Checking that a URL outside the allowlist is rejected..."
${KUBECTL} -n "${NAMESPACE}" wait folder.oss.grafana.m.crossplane.io/disallowed --for=condition=Synced=False --timeout=2m
MESSAGE=$(${KUBECTL} -n "${NAMESPACE}" get folder.oss.grafana.m.crossplane.io/disallowed \
	-o jsonpath='{.status.conditions[?(@.type=="Synced")].message}')
[[ "${MESSAGE}" == *"may not receive the injected identity token"* ]] || fail "unexpected message: ${MESSAGE}"

echo "Waiting ${ROTATION_WAIT}s for the first token to expire..."
POD_BEFORE=$(provider_pod)
sleep "${ROTATION_WAIT}"

echo "Checking that the rotated token is used without a restart..."
${KUBECTL} -n "${NAMESPACE}" patch folder.oss.grafana.m.crossplane.io/providerconfig --type=merge \
	-p '{"spec":{"forProvider":{"title":"After rotation"}}}'
${KUBECTL} -n "${NAMESPACE}" wait folder.oss.grafana.m.crossplane.io/providerconfig --timeout=2m \
	--for=jsonpath='{.status.atProvider.title}'="After rotation"
[[ "$(provider_pod)" == "${POD_BEFORE}" ]] || fail "the provider restarted while waiting for the token to expire"

echo "Cleaning up..."
${KUBECTL} delete -f "${MANIFESTS}/resources.yaml" --timeout=2m

echo "Injected identity tests passed"
