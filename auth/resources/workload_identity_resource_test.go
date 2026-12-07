package resources

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/beyondtrust/terraform-provider-beyondtrust/auth/internal/wiapi"
	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/client"
)

func TestIdpCategoryValidator(t *testing.T) {
	cases := []struct {
		value   string
		wantErr bool
	}{
		{"GitHubActions", false},
		{"AzureEntra", false},
		{"Custom", false},
		{"githubactions", true},
		{"Other", true},
		{"", true},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			req := validator.StringRequest{ConfigValue: types.StringValue(tc.value), Path: path.Root("idp_category")}
			resp := &validator.StringResponse{}
			idpCategoryValidator{}.ValidateString(context.Background(), req, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantErr {
				t.Fatalf("value %q: hasError=%v, want %v", tc.value, got, tc.wantErr)
			}
		})
	}
}

func TestIdpCategoryValidator_SkipsUnknownAndNull(t *testing.T) {
	for _, v := range []types.String{types.StringNull(), types.StringUnknown()} {
		resp := &validator.StringResponse{}
		idpCategoryValidator{}.ValidateString(context.Background(), validator.StringRequest{ConfigValue: v, Path: path.Root("idp_category")}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("expected no error for null/unknown, got %v", resp.Diagnostics)
		}
	}
}

func TestHasAtMostOneTrailingWildcard(t *testing.T) {
	cases := map[string]bool{
		"plain":     true,
		"trailing*": true,
		"*":         true,
		"mid*dle":   false,
		"two**":     false,
		"*lead":     false,
	}
	for value, want := range cases {
		if got := hasAtMostOneTrailingWildcard(value); got != want {
			t.Errorf("hasAtMostOneTrailingWildcard(%q)=%v, want %v", value, got, want)
		}
	}
}

func TestHasValidGitHubSub(t *testing.T) {
	cases := map[string]bool{
		"repo:org/repo:ref:refs/heads/main": true,
		"repo:org/repo*":                    true,
		"repo:org/*":                        true,
		"repo:*":                            false, // wildcard before the slash
		"repo:org":                          false, // no slash
		"org/repo":                          false, // missing repo: prefix
	}
	for value, want := range cases {
		if got := hasValidGitHubSub(value); got != want {
			t.Errorf("hasValidGitHubSub(%q)=%v, want %v", value, got, want)
		}
	}
}

func TestValidateConditions(t *testing.T) {
	cases := []struct {
		name       string
		idp        string
		conditions map[string][]string
		wantErr    bool
	}{
		{"custom valid", idpCustom, map[string][]string{"sub": {"arn:aws:iam::123:role/x"}}, false},
		{"empty value", idpCustom, map[string][]string{"sub": {""}}, true},
		{"mid wildcard", idpCustom, map[string][]string{"sub": {"a*b"}}, true},
		{"github valid", idpGitHubActions, map[string][]string{"sub": {"repo:org/repo:ref:refs/heads/main"}, "ref": {"refs/heads/main"}}, false},
		{"github bad key", idpGitHubActions, map[string][]string{"sub": {"repo:org/repo"}, "not_allowed": {"x"}}, true},
		{"github bad sub", idpGitHubActions, map[string][]string{"sub": {"repo:*"}}, true},
		{"github aud allowed", idpGitHubActions, map[string][]string{"aud": {"https://github.com/myorg"}}, false},
		{"github immutable sub", idpGitHubActions, map[string][]string{"sub": {"repo:org@123/repo@456:ref:refs/heads/main"}}, false},
		{"github bad value chars", idpGitHubActions, map[string][]string{"ref": {"refs/heads/main branch"}}, true},
		{"custom allows any chars", idpCustom, map[string][]string{"sub": {"a b"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := &resource.ValidateConfigResponse{}
			validateConditions(tc.idp, tc.conditions, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantErr {
				t.Fatalf("hasError=%v, want %v (diags: %v)", got, tc.wantErr, resp.Diagnostics)
			}
		})
	}
}

func TestBuildRequest_SendsOneSite(t *testing.T) {
	r := &WorkloadIdentityResource{client: &client.Client{SiteID: "admin-site"}}
	data := &WorkloadIdentityResourceModel{
		ServiceName:      types.StringValue("ci-pipeline"),
		IssuerURL:        types.StringValue("https://token.actions.githubusercontent.com"),
		IdpCategory:      types.StringValue(idpGitHubActions),
		SiteID:           types.StringUnknown(),
		ScopeLevel:       types.StringValue("site"),
		RegisteredScopes: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("admin")}),
		Conditions: types.MapValueMust(types.ListType{ElemType: types.StringType}, map[string]attr.Value{
			"sub": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("repo:org/repo")}),
		}),
		Description: types.StringValue("desc"),
	}

	body, diags := r.buildRequest(context.Background(), data)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	// An omitted site_id defaults to the provider's site.
	want := []wiapi.SiteInput{{SiteID: "admin-site", RegisteredScopes: []string{"admin"}, ScopeLevel: "site"}}
	if !reflect.DeepEqual(body.Sites, want) {
		t.Fatalf("sites = %+v, want %+v", body.Sites, want)
	}

	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"serviceName", "issuerUrl", "idpCategory", "sites", "conditions", "description"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("marshaled body missing key %q: %s", key, b)
		}
	}
	// The flat site fields must not be sent alongside sites[]: the API rejects the combination.
	for _, key := range []string{"siteId", "registeredScopes", "scopeLevel"} {
		if _, ok := raw[key]; ok {
			t.Errorf("marshaled body has flat key %q alongside sites: %s", key, b)
		}
	}
}

func TestEnvelopeUnmarshal(t *testing.T) {
	const payload = `{"issuer":{"identityId":"id-1","siteId":"site-1","organizationId":"org-1","serviceName":"ci-pipeline","issuerUrl":"https://x","idpCategory":"Custom","scopeLevel":"site","registeredScopes":["admin"],"conditions":{"sub":["x"]},"description":"d","sites":[{"siteId":"site-1","expectedAud":"site-1","registeredScopes":["admin"],"scopeLevel":"site"}]}}`
	var env wiapi.Envelope
	if err := json.Unmarshal([]byte(payload), &env); err != nil {
		t.Fatal(err)
	}
	if env.Issuer.IdentityID != "id-1" || env.Issuer.OrganizationID != "org-1" {
		t.Fatalf("unexpected envelope decode: %+v", env.Issuer)
	}
	if got := env.Issuer.Conditions["sub"]; len(got) != 1 || got[0] != "x" {
		t.Fatalf("unexpected conditions: %v", env.Issuer.Conditions)
	}
	want := []wiapi.Site{{SiteID: "site-1", RegisteredScopes: []string{"admin"}, ScopeLevel: "site"}}
	if !reflect.DeepEqual(env.Issuer.Sites, want) {
		t.Fatalf("sites = %+v, want %+v", env.Issuer.Sites, want)
	}
}

func oneSite(siteID, scopeLevel string, scopes ...string) []wiapi.Site {
	return []wiapi.Site{{SiteID: siteID, ScopeLevel: scopeLevel, RegisteredScopes: scopes}}
}

func TestApplyComputed_SetsComputedKeepsRequired(t *testing.T) {
	data := &WorkloadIdentityResourceModel{
		ServiceName: types.StringValue("ci-pipeline"),
		IssuerURL:   types.StringValue("https://x"),
		IdpCategory: types.StringValue(idpCustom),
		SiteID:      types.StringUnknown(),
	}
	applyComputed(data, wiapi.Issuer{
		IdentityID:     "id-1",
		OrganizationID: "org-1",
		Description:    "from-api",
		Sites:          oneSite("site-1", "site", "admin"),
	})
	if data.ID.ValueString() != "id-1" || data.OrganizationID.ValueString() != "org-1" {
		t.Fatalf("computed fields not set: %+v", data)
	}
	if data.SiteID.ValueString() != "site-1" || data.ScopeLevel.ValueString() != "site" || data.Description.ValueString() != "from-api" {
		t.Fatalf("optional+computed fields not set: %+v", data)
	}
	// Required identity fields must be left as planned.
	if data.ServiceName.ValueString() != "ci-pipeline" || data.IssuerURL.ValueString() != "https://x" {
		t.Fatalf("required fields should be unchanged: %+v", data)
	}
}

func TestApplyRead_KeepsImmutableFieldsRefreshesMutable(t *testing.T) {
	data := &WorkloadIdentityResourceModel{
		ServiceName: types.StringValue("KEEP"),
		IssuerURL:   types.StringValue("https://KEEP"),
		IdpCategory: types.StringValue(idpCustom),
	}
	diags := applyRead(context.Background(), data, wiapi.Issuer{
		IdentityID:  "id-1",
		ServiceName: "ci-pipeline",
		IssuerURL:   "https://x",
		Description: "from-api",
		Conditions:  map[string][]string{"sub": {"x"}},
		Sites:       oneSite("site-1", "org", "admin"),
	})
	if diags.HasError() || diags.WarningsCount() != 0 {
		t.Fatalf("unexpected diags: %v", diags)
	}
	// Immutable identity fields are NOT overwritten from the response.
	if data.ServiceName.ValueString() != "KEEP" || data.IssuerURL.ValueString() != "https://KEEP" {
		t.Fatalf("immutable fields should be kept from state: %+v", data)
	}
	// Mutable/computed fields are refreshed.
	if data.ScopeLevel.ValueString() != "org" || data.SiteID.ValueString() != "site-1" {
		t.Fatalf("mutable/computed fields not refreshed: %+v", data)
	}
	if data.RegisteredScopes.IsNull() || len(data.RegisteredScopes.Elements()) != 1 {
		t.Fatalf("registered_scopes not refreshed: %+v", data.RegisteredScopes)
	}
	if data.Conditions.IsNull() || len(data.Conditions.Elements()) != 1 {
		t.Fatalf("conditions not refreshed: %+v", data.Conditions)
	}
}

func TestApplyRead_SiteMovedOutOfBandShowsAsDrift(t *testing.T) {
	data := &WorkloadIdentityResourceModel{SiteID: types.StringValue("site-1")}
	applyRead(context.Background(), data, wiapi.Issuer{IdentityID: "id-1", Sites: oneSite("site-2", "site", "secrets")})
	if data.SiteID.ValueString() != "site-2" {
		t.Fatalf("site_id should follow the identity's only binding, got %q", data.SiteID.ValueString())
	}
}

func TestApplyRead_MultipleSitesReadsManagedSiteAndWarns(t *testing.T) {
	data := &WorkloadIdentityResourceModel{SiteID: types.StringValue("site-2")}
	diags := applyRead(context.Background(), data, wiapi.Issuer{
		IdentityID: "id-1",
		Sites: []wiapi.Site{
			{SiteID: "site-1", ScopeLevel: "org", RegisteredScopes: []string{"admin"}},
			{SiteID: "site-2", ScopeLevel: "site", RegisteredScopes: []string{"secrets"}},
		},
	})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if diags.WarningsCount() != 1 {
		t.Fatalf("want one warning for the extra binding, got %v", diags)
	}
	var scopes []string
	data.RegisteredScopes.ElementsAs(context.Background(), &scopes, false)
	if data.SiteID.ValueString() != "site-2" || data.ScopeLevel.ValueString() != "site" || !reflect.DeepEqual(scopes, []string{"secrets"}) {
		t.Fatalf("should read the binding for the site in state: %+v", data)
	}
}

func TestApplyRead_UnboundIdentityPlansRebind(t *testing.T) {
	data := &WorkloadIdentityResourceModel{SiteID: types.StringValue("site-1")}
	diags := applyRead(context.Background(), data, wiapi.Issuer{IdentityID: "id-1"})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if !data.SiteID.IsNull() || !data.ScopeLevel.IsNull() || len(data.RegisteredScopes.Elements()) != 0 {
		t.Fatalf("an unbound identity should read as no site and no scopes: %+v", data)
	}
}

func TestApplyRead_AfterImportFillsNullImmutableFields(t *testing.T) {
	// After ImportState only id is set; everything else is null.
	data := &WorkloadIdentityResourceModel{
		ServiceName: types.StringNull(),
		IssuerURL:   types.StringNull(),
		IdpCategory: types.StringNull(),
		SiteID:      types.StringNull(),
	}
	diags := applyRead(context.Background(), data, wiapi.Issuer{
		IdentityID:  "id-1",
		ServiceName: "ci-pipeline",
		IssuerURL:   "https://x",
		IdpCategory: idpCustom,
		Conditions:  map[string][]string{"sub": {"x"}},
		Sites:       oneSite("site-1", "site", "secrets"),
	})
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if data.ServiceName.ValueString() != "ci-pipeline" || data.IssuerURL.ValueString() != "https://x" || data.IdpCategory.ValueString() != idpCustom {
		t.Fatalf("null immutable fields should be filled from the response: %+v", data)
	}
	if data.SiteID.ValueString() != "site-1" {
		t.Fatalf("site_id should be filled from the binding, got %q", data.SiteID.ValueString())
	}
}

func TestApplyRead_AfterImportLeavesFieldNullWhenResponseEmpty(t *testing.T) {
	data := &WorkloadIdentityResourceModel{ServiceName: types.StringNull()}
	applyRead(context.Background(), data, wiapi.Issuer{IdentityID: "id-1"})
	if !data.ServiceName.IsNull() {
		t.Fatalf("empty response value should leave the field null, got %q", data.ServiceName.ValueString())
	}
}
