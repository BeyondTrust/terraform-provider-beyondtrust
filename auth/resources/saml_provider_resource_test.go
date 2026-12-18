package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/beyondtrust/terraform-provider-beyondtrust/auth/internal/samlapi"
	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/client"
)

const (
	testAdminSite = "11111111-2222-3333-4444-555555555555"
	testOrgID     = "11111111-2222-3333-4444-555555555555"
	testCert      = "MIIBszCCAVmgAwIBAgIUQ2VydA=="
)

func TestACSURL(t *testing.T) {
	cases := []struct {
		name   string
		apiURL string
		id     string
		want   string
		wantOK bool
	}{
		{"commercial", "https://api.beyondtrust.io", "abc", "https://login.beyondtrust.io/saml2/abc/Acs", true},
		{"govcloud", "https://api.gov.beyondtrust.io", "abc", "https://login.gov.beyondtrust.io/saml2/abc/Acs", true},
		{"trailing path and port are ignored", "https://API.beyondtrust.io:443/v1/", "abc", "https://login.beyondtrust.io/saml2/abc/Acs", true},
		{"host without api prefix", "http://127.0.0.1:8080", "abc", "", false},
		{"empty id", "https://api.beyondtrust.io", "", "", false},
		{"unparseable", "://nope", "abc", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := samlapi.ACSURL(tc.apiURL, tc.id)
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

// fakeSamlAPI is an in-memory stand-in for the auth service's SAML provider endpoints.
type fakeSamlAPI struct {
	mu        sync.Mutex
	providers map[string]samlapi.Provider
	nextID    int
	requests  []samlapi.Request // bodies of every POST and PUT, in order
	deleteErr int               // when non-zero, DELETE answers with this status
}

func newFakeSamlAPI(t *testing.T) (*fakeSamlAPI, *client.Client) {
	t.Helper()
	f := &fakeSamlAPI{providers: map[string]samlapi.Provider{}}
	server := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(server.Close)

	c, err := client.NewClient(&client.Config{
		BaseURL:     server.URL,
		AccessToken: "test-token",
		SiteID:      testAdminSite,
		Timeout:     "30s",
	})
	require.NoError(t, err)
	return f, c
}

func (f *fakeSamlAPI) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	prefix := "/site/" + testAdminSite + "/platform/auth"
	p := strings.TrimPrefix(r.URL.Path, prefix)
	w.Header().Set("Content-Type", "application/json")

	switch {
	case r.Method == http.MethodGet && p == "/SAMLProviders":
		list := samlapi.ListResponse{AuthProviders: []samlapi.Provider{}}
		for _, v := range f.providers {
			list.AuthProviders = append(list.AuthProviders, v)
		}
		_ = json.NewEncoder(w).Encode(list)

	case r.Method == http.MethodPost && p == "/SAMLProvider":
		var req samlapi.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.requests = append(f.requests, req)
		for _, existing := range f.providers {
			if strings.EqualFold(existing.ProviderName, req.ProviderName) {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"message":"A provider with the name specified already exists."}`))
				return
			}
		}
		f.nextID++
		prov := providerFromRequest(fmt.Sprintf("00000000-0000-0000-0000-%012d", f.nextID), req)
		f.providers[prov.ID] = prov
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(samlapi.CreateResponse{Provider: prov})

	case r.Method == http.MethodPut && strings.HasPrefix(p, "/SAMLProvider/"):
		id := strings.TrimPrefix(p, "/SAMLProvider/")
		if _, ok := f.providers[id]; !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"A provider with the specified id could not be found."}`))
			return
		}
		var req samlapi.Request
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.requests = append(f.requests, req)
		f.providers[id] = providerFromRequest(id, req)
		_, _ = w.Write([]byte(`{}`))

	case r.Method == http.MethodDelete && strings.HasPrefix(p, "/SAMLProvider/"):
		id := strings.TrimPrefix(p, "/SAMLProvider/")
		if f.deleteErr != 0 {
			w.WriteHeader(f.deleteErr)
			_, _ = w.Write([]byte(`{"message":"delete failed"}`))
			return
		}
		if _, ok := f.providers[id]; !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
			return
		}
		delete(f.providers, id)
		_, _ = w.Write([]byte(`{}`))

	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"no route"}`))
	}
}

// providerFromRequest stores a request the way the auth service does: the organization comes
// from the caller's token, never from the body.
func providerFromRequest(id string, req samlapi.Request) samlapi.Provider {
	return samlapi.Provider{
		ID:                          id,
		OrganizationID:              testOrgID,
		ProviderName:                req.ProviderName,
		ServiceProviderEntityID:     req.ServiceProviderEntityID,
		ServiceProviderCertificates: req.ServiceProviderCertificates,
		IdentityProviderEntityID:    req.IdentityProviderEntityID,
		IdentityProviderCerts:       req.IdentityProviderCerts,
		IdentityProviderBindingType: req.IdentityProviderBindingType,
		IdentityProviderSignOnURL:   req.IdentityProviderSignOnURL,
		DomainName:                  req.DomainName,
		PiiRegion:                   req.PiiRegion,
		ForceAuthentication:         req.ForceAuthentication,
	}
}

func samlSchema(t *testing.T) resource.SchemaResponse {
	t.Helper()
	var resp resource.SchemaResponse
	(&SamlProviderResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError())
	return resp
}

func baseModel(t *testing.T) SamlProviderResourceModel {
	t.Helper()
	certs, d := types.ListValueFrom(context.Background(), types.StringType, []string{testCert})
	require.False(t, d.HasError())
	return SamlProviderResourceModel{
		ProviderName:        types.StringValue("Auth0"),
		SPEntityID:          types.StringValue("urn:beyondtrust:pathfinder:my-org"),
		IdPEntityID:         types.StringValue("urn:dev.us.auth0.com"),
		IdPCertificates:     certs,
		IdPSignOnURL:        types.StringValue("https://dev.us.auth0.com/samlp/client123"),
		IdPBindingType:      types.StringValue(samlapi.BindingPost),
		DomainName:          types.StringValue(""),
		ForceAuthentication: types.BoolNull(),
		ID:                  types.StringUnknown(),
		OrganizationID:      types.StringUnknown(),
		ACSURL:              types.StringUnknown(),
	}
}

func toPlan(t *testing.T, s resource.SchemaResponse, m SamlProviderResourceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: s.Schema, Raw: tftypes.NewValue(s.Schema.Type().TerraformType(context.Background()), nil)}
	require.False(t, plan.Set(context.Background(), &m).HasError())
	return plan
}

func emptyState(s resource.SchemaResponse) tfsdk.State {
	return tfsdk.State{Schema: s.Schema, Raw: tftypes.NewValue(s.Schema.Type().TerraformType(context.Background()), nil)}
}

func stateModel(t *testing.T, st tfsdk.State) SamlProviderResourceModel {
	t.Helper()
	var m SamlProviderResourceModel
	require.False(t, st.Get(context.Background(), &m).HasError())
	return m
}

func requireNoErrors(t *testing.T, d diag.Diagnostics) {
	t.Helper()
	require.False(t, d.HasError(), "unexpected diagnostics: %v", d)
}

func TestSamlProviderResource_Lifecycle(t *testing.T) {
	ctx := context.Background()
	api, c := newFakeSamlAPI(t)
	r := &SamlProviderResource{client: c}
	s := samlSchema(t)

	// Create
	createResp := &resource.CreateResponse{State: emptyState(s)}
	r.Create(ctx, resource.CreateRequest{Plan: toPlan(t, s, baseModel(t))}, createResp)
	requireNoErrors(t, createResp.Diagnostics)

	created := stateModel(t, createResp.State)
	assert.Equal(t, "00000000-0000-0000-0000-000000000001", created.ID.ValueString())
	assert.Equal(t, testOrgID, created.OrganizationID.ValueString())
	assert.True(t, created.ACSURL.IsNull(), "a test server host cannot yield a login host")
	assert.True(t, created.ForceAuthentication.IsNull())

	require.Len(t, api.requests, 1)
	sent := api.requests[0]
	assert.Equal(t, testAdminSite, sent.OrganizationID, "the org is filled in from the admin site, never from config")
	assert.Equal(t, []string{testCert}, sent.IdentityProviderCerts)
	assert.Equal(t, samlapi.BindingPost, sent.IdentityProviderBindingType)
	assert.Equal(t, []string{}, sent.ServiceProviderCertificates)
	assert.Nil(t, sent.PiiRegion)
	assert.Nil(t, sent.ForceAuthentication)

	// A region set outside Terraform must survive an update.
	region := "eu-central-1"
	stored := api.providers[created.ID.ValueString()]
	stored.PiiRegion = &region
	api.providers[created.ID.ValueString()] = stored

	// Update in place
	updated := created
	updated.ProviderName = types.StringValue("Auth0 Dev")
	updated.ForceAuthentication = types.BoolValue(true)
	updateResp := &resource.UpdateResponse{State: createResp.State}
	r.Update(ctx, resource.UpdateRequest{Plan: toPlan(t, s, updated), State: createResp.State}, updateResp)
	requireNoErrors(t, updateResp.Diagnostics)

	afterUpdate := stateModel(t, updateResp.State)
	assert.Equal(t, "Auth0 Dev", afterUpdate.ProviderName.ValueString())
	assert.True(t, afterUpdate.ForceAuthentication.ValueBool())
	assert.Equal(t, created.ID, afterUpdate.ID, "update keeps the id, so the ACS URL never changes")

	require.Len(t, api.requests, 2)
	require.NotNil(t, api.requests[1].PiiRegion, "update must carry the stored region through")
	assert.Equal(t, region, *api.requests[1].PiiRegion)

	// Read reflects the server
	readResp := &resource.ReadResponse{State: updateResp.State}
	r.Read(ctx, resource.ReadRequest{State: updateResp.State}, readResp)
	requireNoErrors(t, readResp.Diagnostics)
	assert.Equal(t, afterUpdate, stateModel(t, readResp.State))

	// Delete
	deleteResp := &resource.DeleteResponse{State: readResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, deleteResp)
	requireNoErrors(t, deleteResp.Diagnostics)
	assert.Empty(t, api.providers)

	// Read after an out-of-band delete drops the resource from state
	goneResp := &resource.ReadResponse{State: readResp.State}
	r.Read(ctx, resource.ReadRequest{State: readResp.State}, goneResp)
	requireNoErrors(t, goneResp.Diagnostics)
	assert.True(t, goneResp.State.Raw.IsNull(), "a provider that no longer exists is removed from state")
}

func TestSamlProviderResource_CreateConflictSurfacesMessage(t *testing.T) {
	ctx := context.Background()
	api, c := newFakeSamlAPI(t)
	api.providers["existing"] = samlapi.Provider{ID: "existing", ProviderName: "auth0"}
	r := &SamlProviderResource{client: c}
	s := samlSchema(t)

	resp := &resource.CreateResponse{State: emptyState(s)}
	r.Create(ctx, resource.CreateRequest{Plan: toPlan(t, s, baseModel(t))}, resp)
	require.True(t, resp.Diagnostics.HasError())
	assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "already exists")
}

func TestSamlProviderResource_DeleteTreatsNotFoundAsDone(t *testing.T) {
	ctx := context.Background()
	_, c := newFakeSamlAPI(t)
	r := &SamlProviderResource{client: c}
	s := samlSchema(t)

	m := baseModel(t)
	m.ID = types.StringValue("already-gone")
	m.OrganizationID = types.StringValue(testOrgID)
	m.ACSURL = types.StringNull()
	st := emptyState(s)
	require.False(t, st.Set(ctx, &m).HasError())

	resp := &resource.DeleteResponse{State: st}
	r.Delete(ctx, resource.DeleteRequest{State: st}, resp)
	requireNoErrors(t, resp.Diagnostics)
}

func TestSamlProviderResource_DeleteSurfacesOtherErrors(t *testing.T) {
	ctx := context.Background()
	api, c := newFakeSamlAPI(t)
	api.deleteErr = http.StatusForbidden
	r := &SamlProviderResource{client: c}
	s := samlSchema(t)

	m := baseModel(t)
	m.ID = types.StringValue("some-id")
	m.OrganizationID = types.StringValue(testOrgID)
	m.ACSURL = types.StringNull()
	st := emptyState(s)
	require.False(t, st.Set(ctx, &m).HasError())

	resp := &resource.DeleteResponse{State: st}
	r.Delete(ctx, resource.DeleteRequest{State: st}, resp)
	assert.True(t, resp.Diagnostics.HasError())
}

func TestSamlProviderResource_ValidateConfig(t *testing.T) {
	ctx := context.Background()
	s := samlSchema(t)

	twoCerts, _ := types.ListValueFrom(ctx, types.StringType, []string{testCert, testCert})
	threeCerts, _ := types.ListValueFrom(ctx, types.StringType, []string{testCert, testCert, testCert})
	noCerts, _ := types.ListValueFrom(ctx, types.StringType, []string{})

	cases := []struct {
		name        string
		mutate      func(*SamlProviderResourceModel)
		wantErr     bool
		wantWarning bool
	}{
		{"valid", func(*SamlProviderResourceModel) {}, false, false},
		{"two certificates for rotation", func(m *SamlProviderResourceModel) { m.IdPCertificates = twoCerts }, false, false},
		{"three certificates", func(m *SamlProviderResourceModel) { m.IdPCertificates = threeCerts }, true, false},
		{"no certificates", func(m *SamlProviderResourceModel) { m.IdPCertificates = noCerts }, true, false},
		{"redirect binding", func(m *SamlProviderResourceModel) { m.IdPBindingType = types.StringValue("Redirect") }, false, false},
		{"bad binding", func(m *SamlProviderResourceModel) { m.IdPBindingType = types.StringValue("post") }, true, false},
		{"http sign-on url", func(m *SamlProviderResourceModel) { m.IdPSignOnURL = types.StringValue("http://idp.example.com/sso") }, true, false},
		{"relative sign-on url", func(m *SamlProviderResourceModel) { m.IdPSignOnURL = types.StringValue("/sso") }, true, false},
		{"blank provider name", func(m *SamlProviderResourceModel) { m.ProviderName = types.StringValue("  ") }, true, false},
		{"unknown values are not judged", func(m *SamlProviderResourceModel) {
			m.IdPSignOnURL = types.StringUnknown()
			m.IdPCertificates = types.ListUnknown(types.StringType)
		}, false, false},
		{"domain set warns", func(m *SamlProviderResourceModel) { m.DomainName = types.StringValue("example.com") }, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := baseModel(t)
			tc.mutate(&m)
			cfg := tfsdk.Config{Schema: s.Schema, Raw: toPlan(t, s, m).Raw}

			resp := &resource.ValidateConfigResponse{}
			(&SamlProviderResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: cfg}, resp)
			assert.Equal(t, tc.wantErr, resp.Diagnostics.HasError(), "errors: %v", resp.Diagnostics.Errors())
			assert.Equal(t, tc.wantWarning, resp.Diagnostics.WarningsCount() > 0, "warnings: %v", resp.Diagnostics.Warnings())
		})
	}
}
