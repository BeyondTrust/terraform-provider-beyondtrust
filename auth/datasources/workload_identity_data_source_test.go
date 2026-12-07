package datasources

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/beyondtrust/terraform-provider-beyondtrust/auth/internal/wiapi"
)

func TestValidateLookup(t *testing.T) {
	str := types.StringValue
	null := types.StringNull()
	cases := []struct {
		name    string
		data    WorkloadIdentityDataSourceModel
		wantErr bool
	}{
		{"by id", WorkloadIdentityDataSourceModel{ID: str("id-1"), ServiceName: null, SiteID: null}, false},
		{"by name", WorkloadIdentityDataSourceModel{ID: null, ServiceName: str("ci-pipeline"), SiteID: null}, false},
		{"by name on site", WorkloadIdentityDataSourceModel{ID: null, ServiceName: str("ci-pipeline"), SiteID: str("site-1")}, false},
		{"unknown name", WorkloadIdentityDataSourceModel{ID: null, ServiceName: types.StringUnknown(), SiteID: null}, false},
		{"neither", WorkloadIdentityDataSourceModel{ID: null, ServiceName: null, SiteID: null}, true},
		{"both", WorkloadIdentityDataSourceModel{ID: str("id-1"), ServiceName: str("ci-pipeline"), SiteID: null}, true},
		{"id with site", WorkloadIdentityDataSourceModel{ID: str("id-1"), ServiceName: null, SiteID: str("site-1")}, true},
		{"name with slash", WorkloadIdentityDataSourceModel{ID: null, ServiceName: str("a/b"), SiteID: null}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateLookup(tc.data, &diags)
			if got := diags.HasError(); got != tc.wantErr {
				t.Fatalf("hasError=%v, want %v (diags: %v)", got, tc.wantErr, diags)
			}
		})
	}
}

var twoSites = wiapi.Issuer{
	IdentityID:     "id-1",
	ServiceName:    "ci-pipeline",
	IssuerURL:      "https://x",
	IdpCategory:    "Custom",
	OrganizationID: "org-1",
	Conditions:     map[string][]string{"sub": {"x"}},
	Description:    "d",
	Sites: []wiapi.Site{
		{SiteID: "site-a", ScopeLevel: "org", RegisteredScopes: []string{"admin"}},
		{SiteID: "site-b", ScopeLevel: "site", RegisteredScopes: []string{"secrets"}},
	},
}

func scopesOf(t *testing.T, l types.List) []string {
	t.Helper()
	var out []string
	if diags := l.ElementsAs(context.Background(), &out, false); diags.HasError() {
		t.Fatal(diags)
	}
	return out
}

func TestApplyIdentity_NameLookupDescribesLookupSite(t *testing.T) {
	var data WorkloadIdentityDataSourceModel
	if diags := applyIdentity(context.Background(), &data, twoSites, "SITE-B"); diags.HasError() {
		t.Fatal(diags)
	}
	// site_id keeps the configured spelling; the access comes from the matching binding.
	if data.SiteID.ValueString() != "SITE-B" || data.ScopeLevel.ValueString() != "site" {
		t.Fatalf("flat fields should describe the lookup site: %+v", data)
	}
	if got := scopesOf(t, data.RegisteredScopes); !reflect.DeepEqual(got, []string{"secrets"}) {
		t.Fatalf("registered_scopes = %v", got)
	}
	if len(data.Sites.Elements()) != 2 {
		t.Fatalf("sites should list every binding: %v", data.Sites)
	}
	if data.ID.ValueString() != "id-1" || data.ServiceName.ValueString() != "ci-pipeline" || data.OrganizationID.ValueString() != "org-1" {
		t.Fatalf("identity fields not set: %+v", data)
	}
}

func TestApplyIdentity_IDLookupMultiSiteLeavesFlatFieldsNull(t *testing.T) {
	var data WorkloadIdentityDataSourceModel
	if diags := applyIdentity(context.Background(), &data, twoSites, ""); diags.HasError() {
		t.Fatal(diags)
	}
	if !data.SiteID.IsNull() || !data.ScopeLevel.IsNull() || !data.RegisteredScopes.IsNull() {
		t.Fatalf("flat fields should be null for a multi-site identity: %+v", data)
	}
	if len(data.Sites.Elements()) != 2 {
		t.Fatalf("sites should list every binding: %v", data.Sites)
	}
}

func TestApplyIdentity_IDLookupSingleSite(t *testing.T) {
	iss := twoSites
	iss.Sites = iss.Sites[:1]
	var data WorkloadIdentityDataSourceModel
	if diags := applyIdentity(context.Background(), &data, iss, ""); diags.HasError() {
		t.Fatal(diags)
	}
	if data.SiteID.ValueString() != "site-a" || data.ScopeLevel.ValueString() != "org" {
		t.Fatalf("flat fields should describe the only binding: %+v", data)
	}
	if got := scopesOf(t, data.RegisteredScopes); !reflect.DeepEqual(got, []string{"admin"}) {
		t.Fatalf("registered_scopes = %v", got)
	}
}
