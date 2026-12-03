package grafana

import (
	"fmt"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reference"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
)

const (
	// SelfPackagePath is the golang path for this package.
	SelfPackagePath = "github.com/grafana/crossplane-provider-grafana/v2/config/grafana"
)

func computedFieldExtractor(field string) string {
	return fmt.Sprintf("%s.ComputedFieldExtractor(%q)", SelfPackagePath, field)
}

// nolint: golint
func ComputedFieldExtractor(field string) reference.ExtractValueFn {
	return func(mg xpresource.Managed) string {
		paved, err := fieldpath.PaveObject(mg)
		if err != nil {
			return ""
		}
		r, err := paved.GetString("status.atProvider." + field)
		if err != nil {
			return ""
		}
		return r
	}
}

func fieldExtractor(field string) string {
	return fmt.Sprintf("%s.FieldExtractor(%q)", SelfPackagePath, field)
}

// nolint: golint
func FieldExtractor(field string) reference.ExtractValueFn {
	return func(mg xpresource.Managed) string {
		paved, err := fieldpath.PaveObject(mg)
		if err != nil {
			return ""
		}
		r, err := paved.GetString("spec.forProvider." + field)
		if err != nil {
			return ""
		}
		return r
	}
}

func orgLocalIDExtractor() string {
	return fmt.Sprintf("%s.OrgLocalIDExtractor()", SelfPackagePath)
}

// OrgLocalIDExtractor returns the external name without the "<orgID>:" prefix
// that the Terraform provider adds to the IDs of org-scoped resources, such as
// grafana_organization_user. Fields that are parsed as plain numeric IDs need
// the local part only.
// nolint: golint
func OrgLocalIDExtractor() reference.ExtractValueFn {
	return func(mg xpresource.Managed) string {
		id := meta.GetExternalName(mg)
		if _, local, ok := strings.Cut(id, ":"); ok {
			return local
		}
		return id
	}
}

// nolint: unparam
func optionalFieldExtractor(field string) string {
	return fmt.Sprintf("%s.OptionalFieldExtractor(%q)", SelfPackagePath, field)
}

// nolint: golint
func OptionalFieldExtractor(field string) reference.ExtractValueFn {
	return func(mg xpresource.Managed) string {
		res := FieldExtractor(field)(mg)
		if res != "" {
			return res
		}
		return ComputedFieldExtractor(field)(mg)
	}
}
