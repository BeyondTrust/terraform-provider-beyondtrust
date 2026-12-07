package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/beyondtrust/terraform-provider-beyondtrust/auth/internal/wiapi"
)

// gitHubActionsValuePattern is the auth service's character set for GitHub Actions condition
// values: letters, numbers and : / - _ . * @ ('@' for GitHub's immutable sub format).
var gitHubActionsValuePattern = regexp.MustCompile(`^[A-Za-z0-9:/\-_.*@]+$`)

// applyComputed sets the server-assigned and optional+computed fields from a create/update
// response. The required, config-driven fields (service_name, issuer_url, idp_category,
// conditions, registered_scopes) are intentionally left as their planned values so the
// post-apply state matches the plan.
func applyComputed(data *WorkloadIdentityResourceModel, iss wiapi.Issuer) diag.Diagnostics {
	data.ID = types.StringValue(iss.IdentityID)
	data.OrganizationID = types.StringValue(iss.OrganizationID)
	data.Description = types.StringValue(iss.Description)

	// A create or update sends exactly one site, so the response holds exactly that binding.
	site, _ := iss.SiteFor(data.SiteID.ValueString())
	data.SiteID = types.StringValue(site.SiteID)
	data.ScopeLevel = types.StringValue(site.ScopeLevel)
	return nil
}

// applyRead refreshes state from a GET response for drift detection. The immutable identity
// fields (service_name, issuer_url, idp_category) are left as their state values: they can't
// change through this API, and the auth service lower-cases the issuer URL / service name in storage,
// so echoing the response back would cause spurious diffs.
//
// The exception is a null state value, which only happens on the first Read after import. Those
// fields are filled from the response; leaving them null would make every import plan a replacement,
// since all three force replacement. An imported config whose values differ from the stored ones
// only by case will still plan a replacement.
//
// The resource models one site. The site's access is read from the binding for the site in
// state, so a binding added out of band leaves the managed one undisturbed; it is surfaced as a
// warning, because the next apply converges the identity back onto the configured site alone.
// An identity with no binding at all reads as having no site and no scopes, which plans an
// update that binds it again.
func applyRead(ctx context.Context, data *WorkloadIdentityResourceModel, iss wiapi.Issuer) diag.Diagnostics {
	var diags diag.Diagnostics

	fillIfNull(&data.ServiceName, iss.ServiceName)
	fillIfNull(&data.IssuerURL, iss.IssuerURL)
	fillIfNull(&data.IdpCategory, iss.IdpCategory)

	data.ID = types.StringValue(iss.IdentityID)
	data.OrganizationID = types.StringValue(iss.OrganizationID)
	data.Description = types.StringValue(iss.Description)

	conditions, d := types.MapValueFrom(ctx, types.ListType{ElemType: types.StringType}, iss.Conditions)
	diags.Append(d...)
	data.Conditions = conditions

	site, bound := iss.SiteFor(data.SiteID.ValueString())
	if !bound {
		data.SiteID = types.StringNull()
		data.ScopeLevel = types.StringNull()
		data.RegisteredScopes = types.ListValueMust(types.StringType, []attr.Value{})
		return diags
	}

	if len(iss.Sites) > 1 {
		diags.AddWarning(
			"Workload identity is bound to more than one site",
			fmt.Sprintf("Workload identity %s is bound to %d sites, but this resource manages only site %s. "+
				"The other bindings were added outside Terraform and will be removed on the next apply that updates this resource.",
				iss.IdentityID, len(iss.Sites), site.SiteID))
	}

	data.SiteID = types.StringValue(site.SiteID)
	data.ScopeLevel = types.StringValue(site.ScopeLevel)

	scopes, d := types.ListValueFrom(ctx, types.StringType, site.RegisteredScopes)
	diags.Append(d...)
	data.RegisteredScopes = scopes

	return diags
}

// fillIfNull sets field to value when field is null and value is non-empty. An empty response
// value leaves the field null rather than writing "", so a missing field still shows up as a diff.
func fillIfNull(field *types.String, value string) {
	if field.IsNull() && value != "" {
		*field = types.StringValue(value)
	}
}

// validateConditions mirrors the auth service condition rules so violations surface at plan time.
func validateConditions(idpCategory string, conditions map[string][]string, resp *resource.ValidateConfigResponse) {
	condPath := path.Root("conditions")

	for key, values := range conditions {
		for _, value := range values {
			if value == "" {
				resp.Diagnostics.AddAttributeError(condPath,
					"Invalid condition value",
					fmt.Sprintf("Condition %q has an empty value, which cannot match anything in an incoming token.", key))
				continue
			}
			if len(value) > maxConditionValueLength {
				resp.Diagnostics.AddAttributeError(condPath,
					"Invalid condition value",
					fmt.Sprintf("Condition %q has a value exceeding the %d-character limit.", key, maxConditionValueLength))
			}
			if !hasAtMostOneTrailingWildcard(value) {
				resp.Diagnostics.AddAttributeError(condPath,
					"Invalid condition value",
					fmt.Sprintf("Condition %q values may include at most one '*', and only at the end.", key))
			}
		}
	}

	if idpCategory == idpGitHubActions {
		for key, values := range conditions {
			if _, ok := gitHubActionsAllowedKeys[key]; !ok {
				resp.Diagnostics.AddAttributeError(condPath,
					"Invalid condition key for GitHub Actions",
					fmt.Sprintf("Condition key %q is not allowed for GitHub Actions.", key))
				continue
			}
			for _, value := range values {
				if value != "" && !gitHubActionsValuePattern.MatchString(value) {
					resp.Diagnostics.AddAttributeError(condPath,
						"Invalid condition value for GitHub Actions",
						fmt.Sprintf("Condition %q contains characters that aren't allowed for GitHub Actions. Use only letters, numbers and : / - _ . * @", key))
				}
			}
			if key == "sub" {
				for _, value := range values {
					if !hasValidGitHubSub(value) {
						resp.Diagnostics.AddAttributeError(condPath,
							"Invalid GitHub Actions 'sub' constraint",
							"'sub' for GitHub Actions must start with 'repo:<owner>/<repo>' (any '*' must come after the slash).")
					}
				}
			}
		}
	}
}

func hasAtMostOneTrailingWildcard(value string) bool {
	first := strings.Index(value, "*")
	if first < 0 {
		return true
	}
	return first == len(value)-1
}

func hasValidGitHubSub(value string) bool {
	const prefix = "repo:"
	if !strings.HasPrefix(value, prefix) {
		return false
	}
	prefixEnd := len(value)
	if star := strings.Index(value, "*"); star >= 0 {
		prefixEnd = star
	}
	return strings.Contains(value[len(prefix):prefixEnd], "/")
}

// idpCategoryValidator validates idp_category against the allowed set.
type idpCategoryValidator struct{}

func (v idpCategoryValidator) Description(_ context.Context) string {
	return "idp_category must be one of: " + strings.Join(validIdpCategories, ", ")
}

func (v idpCategoryValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v idpCategoryValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	for _, allowed := range validIdpCategories {
		if value == allowed {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(req.Path,
		"Invalid idp_category",
		fmt.Sprintf("idp_category must be one of: %s. Got %q.", strings.Join(validIdpCategories, ", "), value))
}
