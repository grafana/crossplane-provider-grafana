/*
Copyright 2021 Upbound Inc.
*/

package config

import (
	"fmt"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/types/name"
	grafanaProvider "github.com/grafana/terraform-provider-grafana/v5/pkg/provider"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// GroupKindOverrides overrides the group and kind of the resource if it matches
// any entry in the GroupMap.
func GroupKindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if f, ok := GroupMap[r.Name]; ok {
			r.ShortGroup, r.Kind = f(r.Name)
		}
	}
}

// KindOverrides overrides the kind of the resources given in KindMap.
func KindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if k, ok := KindMap[r.Name]; ok {
			r.Kind = k
		}
	}
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs and sets the version of those resources to v1beta1
// assuming they will be tested.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if _, ok := GroupMap[r.Name]; ok {
			r.ExternalName = identifierFromProviderTreatingNotFoundDiagnostics()
		}
	}
}

func identifierFromProviderTreatingNotFoundDiagnostics() config.ExternalName {
	externalName := config.IdentifierFromProvider
	externalName.IsNotFoundDiagnosticFn = shouldTreatDiagnosticsAsResourceNotFound
	return externalName
}

func shouldTreatDiagnosticsAsResourceNotFound(diags []*tfprotov6.Diagnostic) bool {
	for _, diag := range diags {
		if diag == nil || diag.Severity != tfprotov6.DiagnosticSeverityError {
			continue
		}

		// The Connections API returns ErrNotFound when a metrics endpoint
		// scrape job does not exist. The upstream Terraform resource reports
		// that error as a diagnostic instead of removing the resource from
		// state. Treat this specific diagnostic as an absent remote resource so
		// that Upjet can proceed with Create.
		if diag.Summary == "failed to get metrics endpoint scrape job" &&
			strings.HasSuffix(diag.Detail, ": not found") {
			return true
		}

		msg := diag.Summary + ": " + diag.Detail

		// Int-typed and composite IDs: parsing the empty id fails.
		if strings.Contains(msg, "parse resource ID") {
			if strings.Contains(msg, `got ""`) ||
				strings.Contains(msg, `id "" does not match expected format`) {
				return true
			}
		}

		// String-typed IDs: the empty id parses successfully as an empty
		// string, causing the API call to hit a list endpoint instead of
		// a get-by-id endpoint. The list endpoint returns a JSON array
		// where a single object is expected.
		if strings.Contains(msg, "cannot unmarshal array") {
			return true
		}
	}
	return false
}

// GroupKindCalculator returns the correct group and kind name for given TF
// resource.
type GroupKindCalculator func(resource string) (string, string)

// ReplaceGroupWords uses given group as the group of the resource and removes
// a number of words in resource name before calculating the kind of the resource.
func ReplaceGroupWords(group string, count int) GroupKindCalculator {
	return func(resource string) (string, string) {
		words := strings.Split(strings.TrimPrefix(resource, "grafana_"), "_")
		snakeKind := strings.Join(words[count:], "_")
		return group, name.NewFromSnake(snakeKind).Camel
	}
}

// CategoryInfo holds the short group name and prefix word count for a resource category.
type CategoryInfo struct {
	ShortGroup string
	WordCount  int
}

// CategoryConfig maps each upstream ResourceCategory string to the short group
// name and the number of prefix words to strip when computing the Kind.
// Category string values match common.ResourceCategory constants from the
// upstream Terraform provider.
var CategoryConfig = map[string]CategoryInfo{
	"Adaptive Traces":        {"adaptivetraces", 2},
	"Agent Observability":    {"agento11y", 1},
	"Alerting":               {"alerting", 0},
	"Grafana Assistant":      {"assistant", 1},
	"Cloud":                  {"cloud", 1},
	"Grafana Enterprise":     {"enterprise", 0},
	"Grafana OSS":            {"oss", 0},
	"Grafana Apps":           {"oss", 0},
	"Machine Learning":       {"ml", 2},
	"OnCall":                 {"oncall", 1},
	"SLO":                    {"slo", 0},
	"Synthetic Monitoring":   {"sm", 2},
	"Cloud Provider":         {"cloudprovider", 2},
	"Cloud Integrations":     {"cloudintegrations", 0},
	"Connections":            {"connections", 1},
	"Fleet Management":       {"fleetmanagement", 2},
	"Frontend Observability": {"frontendobservability", 2},
	"Incident":               {"incident", 1},
	"k6":                     {"k6", 1},
	"Knowledge Graph":        {"asserts", 1},
}

// GroupMap contains all overrides we'd like to make to the default group search.
// It is populated dynamically from the upstream provider's resource categories.
var GroupMap = map[string]GroupKindCalculator{}

func init() {
	for _, r := range grafanaProvider.Resources() {
		cat := string(r.Category)
		cfg, ok := CategoryConfig[cat]
		if !ok {
			panic(fmt.Sprintf(
				"unknown category %q for resource %s\n"+
					"Add an entry to categoryConfig in config/groups.go",
				cat, r.Name))
		}
		GroupMap[r.Name] = ReplaceGroupWords(cfg.ShortGroup, cfg.WordCount)
	}
	for _, r := range grafanaProvider.AppPlatformResources() {
		cat := string(r.Category)
		cfg, ok := CategoryConfig[cat]
		if !ok {
			panic(fmt.Sprintf(
				"unknown category %q for resource %s\n"+
					"Add an entry to categoryConfig in config/groups.go",
				cat, r.Name))
		}
		// App platform resources always strip 2 prefix words (apps_{appname}).
		GroupMap[r.Name] = ReplaceGroupWords(cfg.ShortGroup, 2)
	}
}

// KindMap contains kind string overrides.
var KindMap = map[string]string{}
