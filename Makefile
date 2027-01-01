# ====================================================================================
# Setup Project

PROJECT_NAME := provider-grafana
PROJECT_REPO := github.com/grafana/crossplane-provider-grafana/v2

export TERRAFORM_VERSION := 1.7.5

export TERRAFORM_PROVIDER_SOURCE := grafana/grafana
export TERRAFORM_PROVIDER_REPO := https://github.com/grafana/terraform-provider-grafana
export TERRAFORM_PROVIDER_VERSION := $(shell grep terraform-provider-grafana go.mod | awk '{print $$2}' | sed 's/v//')
export TERRAFORM_DOCS_PATH := docs/resources

PLATFORMS ?= linux_amd64 linux_arm64

# -include will silently skip missing files, which allows us
# to load those files with a target in the Makefile. If only
# "include" was used, the make command would fail and refuse
# to run a target until the include commands succeeded.
-include build/makelib/common.mk

# ====================================================================================
# Setup Output

-include build/makelib/output.mk

# ====================================================================================
# Setup Go

# Set a sane default so that the nprocs calculation below is less noisy on the initial
# loading of this file
NPROCS ?= 1

# each of our test suites starts a kube-apiserver and running many test suites in
# parallel can lead to high CPU utilization. by default we reduce the parallelism
# to half the number of CPU cores.
GO_TEST_PARALLEL := $(shell echo $$(( $(NPROCS) / 2 )))

GO_REQUIRED_VERSION ?= $(shell grep '^go' go.mod | awk '{print $$2}')
GOLANGCILINT_VERSION ?= $(shell grep '^golangci-lint' .tool-versions | awk '{print $$2}')
GO_STATIC_PACKAGES = $(GO_PROJECT)/cmd/provider $(GO_PROJECT)/cmd/generator
GO_LDFLAGS += -X $(GO_PROJECT)/internal/version.Version=$(VERSION)
GO_SUBDIRS += cmd internal apis
-include build/makelib/golang.mk

# ====================================================================================
# Setup Kubernetes tools

KIND_VERSION = v0.30.0
UPTEST_VERSION = v2.1.0
CRDDIFF_VERSION = v0.12.1
# NOTE: CROSSPLANE_CLI_VERSION must be set before the include so that the := in
# k8s_tools.mk picks up the correct version for the binary path.
CROSSPLANE_CLI_VERSION = v2.3.1
-include build/makelib/k8s_tools.mk

# Override Crossplane CLI download target: starting from v2.3.0 the CLI moved
# to its own repository (crossplane/cli) served from cli.crossplane.io with the
# binary renamed from "crank" to "crossplane". The build submodule still uses
# the old releases.crossplane.io URL which returns intermittent 403 errors.
#
# Download to a unique temp file and rename atomically so that parallel make
# invocations needing the same target don't race on the destination path
# (curl exits with code 23 "Failure writing output to destination" when two
# downloads collide on the same file).
$(CROSSPLANE_CLI):
	@$(INFO) installing Crossplane CLI $(CROSSPLANE_CLI_VERSION)
	@mkdir -p $(@D)
	@tmp=$$(mktemp $(@D)/crossplane-cli.XXXXXX) && \
		curl -fsSLo $$tmp https://cli.crossplane.io/$(CROSSPLANE_CLI_CHANNEL)/$(CROSSPLANE_CLI_VERSION)/bin/$(SAFEHOST_PLATFORM)/crossplane && \
		chmod +x $$tmp && \
		mv -f $$tmp $@ || $(FAIL)
	@$(OK) installing Crossplane CLI $(CROSSPLANE_CLI_VERSION)

# Wire `make build.init` to install the Crossplane CLI. The upstream build
# submodule references $(CROSSPLANE_CLI) in recipe bodies (notably the
# xpkg.release.publish.* targets) but never lists it as a prerequisite, so
# make does not build it automatically. The publish-artifacts CI job calls
# `make build.init` to populate tools but, without this, the CLI is missing
# when `make publish` later tries to invoke it.
build.init: $(CROSSPLANE_CLI)

# ====================================================================================
# Setup Images

REGISTRY_ORGS ?= xpkg.upbound.io/grafana
IMAGES = $(PROJECT_NAME)
-include build/makelib/imagelight.mk

# ====================================================================================
# Setup XPKG

XPKG_REG_ORGS ?= xpkg.upbound.io/grafana
# NOTE(hasheddan): skip promoting on xpkg.upbound.io as channel tags are
# inferred.
XPKG_REG_ORGS_NO_PROMOTE ?= xpkg.upbound.io/grafana
XPKGS = $(PROJECT_NAME)
# Allow version tags (v*) to trigger publish.artifacts
RELEASE_BRANCH_FILTER := main master release-% v%
-include build/makelib/xpkg.mk

# ====================================================================================
# Fallthrough

# run `make help` to see the targets and options

# We want submodules to be set up the first time `make` is run.
# We manage the build/ folder and its Makefiles as a submodule.
# The first time `make` is run, the includes of build/*.mk files will
# all fail, and this target will be run. The next time, the default as defined
# by the includes will be run instead.
fallthrough: submodules
	@echo Initial setup complete. Running make again . . .
	@make

# NOTE(hasheddan): we force image building to happen prior to xpkg build so that
# we ensure image is present in daemon.
xpkg.build.provider-grafana: do.build.images

# ====================================================================================
# Setup Terraform for fetching provider schema
TERRAFORM := $(TOOLS_HOST_DIR)/terraform-$(TERRAFORM_VERSION)
TERRAFORM_WORKDIR := $(WORK_DIR)/terraform
TERRAFORM_PROVIDER_SCHEMA := config/schema.json

# terraform init downloads the provider from the Terraform Registry, which can
# briefly serve stale data right after a release, so retry it.
TF_INIT_ATTEMPTS ?= 10
TF_INIT_RETRY_DELAY ?= 30

$(TERRAFORM):
	@$(INFO) installing terraform $(HOSTOS)-$(HOSTARCH)
	@mkdir -p $(TOOLS_HOST_DIR)/tmp-terraform
	@curl -fsSL https://releases.hashicorp.com/terraform/$(TERRAFORM_VERSION)/terraform_$(TERRAFORM_VERSION)_$(SAFEHOST_PLATFORM).zip -o $(TOOLS_HOST_DIR)/tmp-terraform/terraform.zip
	@unzip $(TOOLS_HOST_DIR)/tmp-terraform/terraform.zip -d $(TOOLS_HOST_DIR)/tmp-terraform
	@mv $(TOOLS_HOST_DIR)/tmp-terraform/terraform $(TERRAFORM)
	@rm -fr $(TOOLS_HOST_DIR)/tmp-terraform
	@$(OK) installing terraform $(HOSTOS)-$(HOSTARCH)

$(TERRAFORM_PROVIDER_SCHEMA): $(TERRAFORM)
	@$(INFO) generating provider schema for $(TERRAFORM_PROVIDER_SOURCE) $(TERRAFORM_PROVIDER_VERSION)
	@mkdir -p $(TERRAFORM_WORKDIR)
	@echo '{"terraform":[{"required_providers":[{"provider":{"source":"'"$(TERRAFORM_PROVIDER_SOURCE)"'","version":"'"$(TERRAFORM_PROVIDER_VERSION)"'"}}],"required_version":"'"$(TERRAFORM_VERSION)"'"}]}' > $(TERRAFORM_WORKDIR)/main.tf.json
	@attempt=1; \
	until $(TERRAFORM) -chdir=$(TERRAFORM_WORKDIR) init > $(TERRAFORM_WORKDIR)/terraform-logs.txt 2>&1; do \
		if [ "$$attempt" -ge "$(TF_INIT_ATTEMPTS)" ]; then \
			echo "terraform init failed after $$attempt attempt(s):" >&2; \
			cat $(TERRAFORM_WORKDIR)/terraform-logs.txt >&2; \
			exit 1; \
		fi; \
		echo "terraform init failed (attempt $$attempt/$(TF_INIT_ATTEMPTS)); retrying in $(TF_INIT_RETRY_DELAY)s..." >&2; \
		attempt=$$((attempt + 1)); \
		sleep $(TF_INIT_RETRY_DELAY); \
	done
	@$(TERRAFORM) -chdir=$(TERRAFORM_WORKDIR) providers schema -json=true > $(TERRAFORM_PROVIDER_SCHEMA) 2>> $(TERRAFORM_WORKDIR)/terraform-logs.txt \
		|| { cat $(TERRAFORM_WORKDIR)/terraform-logs.txt >&2; exit 1; }
	@$(OK) generating provider schema for $(TERRAFORM_PROVIDER_SOURCE) $(TERRAFORM_PROVIDER_VERSION)

pull-docs:
	@if [ ! -d "$(WORK_DIR)/$(TERRAFORM_PROVIDER_SOURCE)" ]; then \
  		mkdir -p "$(WORK_DIR)/$(TERRAFORM_PROVIDER_SOURCE)" && \
		git clone -c advice.detachedHead=false --depth 1 --filter=blob:none --branch "v$(TERRAFORM_PROVIDER_VERSION)" --sparse "$(TERRAFORM_PROVIDER_REPO)" "$(WORK_DIR)/$(TERRAFORM_PROVIDER_SOURCE)"; \
	fi
	@git -C "$(WORK_DIR)/$(TERRAFORM_PROVIDER_SOURCE)" sparse-checkout set "$(TERRAFORM_DOCS_PATH)"

GOIMPORTS := $(shell command -v goimports 2>/dev/null)

install.goimports:
ifndef GOIMPORTS
	@$(INFO) installing goimports
	@$(GO) install golang.org/x/tools/cmd/goimports@latest || $(FAIL)
	@$(OK) installing goimports
endif

generate.init: install.goimports $(TERRAFORM_PROVIDER_SCHEMA) pull-docs

.PHONY: install.goimports $(TERRAFORM_PROVIDER_SCHEMA) pull-docs
# ====================================================================================
# Targets

# NOTE: the build submodule currently overrides XDG_CACHE_HOME in order to
# force the Helm 3 to use the .work/helm directory. This causes Go on Linux
# machines to use that directory as the build cache as well. We should adjust
# this behavior in the build submodule because it is also causing Linux users
# to duplicate their build cache, but for now we just make it easier to identify
# its location in CI so that we cache between builds.
go.cachedir:
	@go env GOCACHE

# Update the submodules, such as the common build scripts.
submodules:
	@git submodule sync
	@git submodule update --init --recursive

# This is for running out-of-cluster locally, and is for convenience. Running
# this make target will print out the command which was used. For more control,
# try running the binary directly with different arguments.
run: go.build
	@$(INFO) Running Crossplane locally out-of-cluster . . .
	@# To see other arguments that can be provided, run the command with --help instead
	UPBOUND_CONTEXT="local" $(GO_OUT_DIR)/provider --debug

# ====================================================================================
# End to End Testing
CROSSPLANE_VERSION = 2.0.2
CROSSPLANE_NAMESPACE = upbound-system

# Auto-discover all example YAMLs for uptest; override with UPTEST_EXAMPLE_LIST env var.
# Note: all examples must work against the local Grafana instance deployed by
# cluster/test/setup.sh. Do not add examples that require cloud credentials,
# OnCall, or other infrastructure not available in the local test environment.
UPTEST_EXAMPLE_LIST ?= $(shell find examples -name '*.yaml' -path '*/v1alpha1/*' -not -path 'examples/cloud/*' | sort | tr '\n' ',')

-include build/makelib/local.xpkg.mk
-include build/makelib/controlplane.mk

uptest: $(UPTEST) $(KUBECTL) $(CHAINSAW) $(CROSSPLANE_CLI)
	@$(INFO) running automated tests
	@KUBECTL=$(KUBECTL) CHAINSAW=$(CHAINSAW) CROSSPLANE_CLI=$(CROSSPLANE_CLI) CROSSPLANE_NAMESPACE=$(CROSSPLANE_NAMESPACE) $(UPTEST) e2e "${UPTEST_EXAMPLE_LIST}" --data-source="${UPTEST_DATASOURCE_PATH}" --setup-script=cluster/test/setup.sh --default-conditions="Test" || $(FAIL)
	@$(OK) running automated tests

local-deploy: build controlplane.up local.xpkg.deploy.provider.$(PROJECT_NAME)
	@$(INFO) running locally built provider
	@$(KUBECTL) wait provider.pkg $(PROJECT_NAME) --for condition=Healthy --timeout 5m
	@$(KUBECTL) -n upbound-system wait --for=condition=Available deployment --all --timeout=5m
	@$(OK) running locally built provider

e2e: local-deploy uptest

e2e-oss:
	@find examples/oss -name '*.yaml' -exec make e2e UPTEST_EXAMPLE_LIST={} \;

# Injected identity e2e test: authenticate to a local Grafana with the provider's
# service account token. Takes over 12 minutes, to cover the token rotation.
e2e-injected-identity: local-deploy
	@$(INFO) running injected identity e2e test
	@KUBECTL=$(KUBECTL) bash cluster/test/injected-identity.sh || $(FAIL)
	@$(OK) running injected identity e2e test

# Cloud e2e tests: test compositions against a pre-existing Grafana Cloud stack.
# Requires env vars: GRAFANA_SA_TOKEN, GRAFANA_CLOUD_ACCESS_POLICY_TOKEN, GRAFANA_STACK_SLUG, GRAFANA_TEST_USER
UPTEST_CLOUD_EXAMPLE_LIST ?= $(shell find examples/cloud -name '*.yaml' -path '*/v1alpha1/*' 2>/dev/null | sort | tr '\n' ',')

e2e-cloud: local-deploy uptest-cloud

uptest-cloud: $(UPTEST) $(KUBECTL) $(CHAINSAW) $(CROSSPLANE_CLI)
	@$(INFO) running cloud e2e tests
	@# Substitute GRAFANA_TEST_USER placeholder in cloud example claims (restore on exit)
	@for f in $$(echo "${UPTEST_CLOUD_EXAMPLE_LIST}" | tr ',' ' '); do \
		if [ -f "$$f" ]; then \
			cp "$$f" "$$f.bak"; \
			sed -i "s/PLACEHOLDER_USER_[ABC]/$${GRAFANA_TEST_USER}/g" "$$f"; \
		fi; \
	done; \
	KUBECTL=$(KUBECTL) CHAINSAW=$(CHAINSAW) CROSSPLANE_CLI=$(CROSSPLANE_CLI) CROSSPLANE_NAMESPACE=$(CROSSPLANE_NAMESPACE) \
		GRAFANA_SA_TOKEN=$${GRAFANA_SA_TOKEN} GRAFANA_CLOUD_ACCESS_POLICY_TOKEN=$${GRAFANA_CLOUD_ACCESS_POLICY_TOKEN} GRAFANA_STACK_SLUG=$${GRAFANA_STACK_SLUG} \
		$(UPTEST) e2e "${UPTEST_CLOUD_EXAMPLE_LIST}" \
		--data-source="${UPTEST_DATASOURCE_PATH}" \
		--setup-script=cluster/test/setup-cloud.sh \
		--default-conditions="Ready"; \
	rc=$$?; \
	for f in $$(echo "${UPTEST_CLOUD_EXAMPLE_LIST}" | tr ',' ' '); do \
		if [ -f "$$f.bak" ]; then mv "$$f.bak" "$$f"; fi; \
	done; \
	[ $$rc -eq 0 ] || $(FAIL)
	@$(OK) running cloud e2e tests

teardown-cloud: $(KUBECTL)
	@$(INFO) tearing down cloud resources
	@KUBECTL=$(KUBECTL) bash cluster/test/teardown-cloud.sh || $(FAIL)
	@$(OK) tearing down cloud resources

crddiff: $(UPTEST)
	@$(INFO) Checking breaking CRD schema changes
	@for crd in $${MODIFIED_CRD_LIST}; do \
		if ! git cat-file -e "$${GITHUB_BASE_REF}:$${crd}" 2>/dev/null; then \
			echo "CRD $${crd} does not exist in the $${GITHUB_BASE_REF} branch. Skipping..." ; \
			continue ; \
		fi ; \
		echo "Checking $${crd} for breaking API changes..." ; \
		changes_detected=$$(go run github.com/upbound/uptest/cmd/crddiff@$(CRDDIFF_VERSION) revision --enable-upjet-extensions <(git cat-file -p "$${GITHUB_BASE_REF}:$${crd}") "$${crd}" 2>&1) ; \
		if [[ $$? != 0 ]] ; then \
			printf "\033[31m"; echo "Breaking change detected!"; printf "\033[0m" ; \
			echo "$${changes_detected}" ; \
			echo ; \
		fi ; \
	done
	@$(OK) Checking breaking CRD schema changes

schema-version-diff:
	@$(INFO) Checking for native state schema version changes
	@export PREV_PROVIDER_VERSION=$$(git cat-file -p "${GITHUB_BASE_REF}:Makefile" | sed -nr 's/^export[[:space:]]*TERRAFORM_PROVIDER_VERSION[[:space:]]*:=[[:space:]]*(.+)/\1/p'); \
	echo Detected previous Terraform provider version: $${PREV_PROVIDER_VERSION}; \
	echo Current Terraform provider version: $${TERRAFORM_PROVIDER_VERSION}; \
	mkdir -p $(WORK_DIR); \
	git cat-file -p "$${GITHUB_BASE_REF}:config/schema.json" > "$(WORK_DIR)/schema.json.$${PREV_PROVIDER_VERSION}"; \
	./scripts/version_diff.py config/generated.lst "$(WORK_DIR)/schema.json.$${PREV_PROVIDER_VERSION}" config/schema.json
	@$(OK) Checking for native state schema version changes

.PHONY: submodules fallthrough run crds.clean

# ====================================================================================
# Release

release:
	@./scripts/release.sh

.PHONY: release

# ====================================================================================
# Special Targets

define CROSSPLANE_MAKE_HELP
Crossplane Targets:
    submodules            Update the submodules, such as the common build scripts.
    run                   Run crossplane locally, out-of-cluster. Useful for development.

endef
# The reason CROSSPLANE_MAKE_HELP is used instead of CROSSPLANE_HELP is because the crossplane
# binary will try to use CROSSPLANE_HELP if it is set, and this is for something different.
export CROSSPLANE_MAKE_HELP

crossplane.help:
	@echo "$$CROSSPLANE_MAKE_HELP"

help-special: crossplane.help

.PHONY: crossplane.help help-special

# TODO(negz): Update CI to use these targets.
vendor: modules.download
vendor.check: modules.check
