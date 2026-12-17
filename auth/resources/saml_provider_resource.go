package resources

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/beyondtrust/terraform-provider-beyondtrust/auth/internal/samlapi"
	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/client"
)

var (
	_ resource.Resource                   = &SamlProviderResource{}
	_ resource.ResourceWithImportState    = &SamlProviderResource{}
	_ resource.ResourceWithValidateConfig = &SamlProviderResource{}
)

// The auth service accepts one or two IdP signing certificates (two allow rotation).
const (
	minIdpCertificates = 1
	maxIdpCertificates = 2
)

func NewSamlProviderResource() resource.Resource {
	return &SamlProviderResource{}
}

// SamlProviderResource manages a SAML identity provider configuration in the BeyondTrust
// auth service, letting an organization's users sign in through an external IdP.
type SamlProviderResource struct {
	client *client.Client
}

// SamlProviderResourceModel describes the resource data model.
type SamlProviderResourceModel struct {
	ProviderName        types.String `tfsdk:"provider_name"`
	SPEntityID          types.String `tfsdk:"sp_entity_id"`
	IdPEntityID         types.String `tfsdk:"idp_entity_id"`
	IdPCertificates     types.List   `tfsdk:"idp_certificates"`
	IdPSignOnURL        types.String `tfsdk:"idp_sign_on_url"`
	IdPBindingType      types.String `tfsdk:"idp_binding_type"`
	DomainName          types.String `tfsdk:"domain_name"`
	ForceAuthentication types.Bool   `tfsdk:"force_authentication"`
	ID                  types.String `tfsdk:"id"`
	OrganizationID      types.String `tfsdk:"organization_id"`
	ACSURL              types.String `tfsdk:"acs_url"`
}

func (r *SamlProviderResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auth_saml_provider"
}

func (r *SamlProviderResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a SAML identity provider for the organization, so its users can sign in to BeyondTrust through an external IdP. Every attribute is public configuration; nothing secret is stored in state. There is no get-by-id endpoint, so reads list the organization's providers and only the first page (up to 200 providers) is searched.",
		Attributes: map[string]schema.Attribute{
			"provider_name": schema.StringAttribute{
				Description: "Display name of the provider. Unique within the organization (case-insensitive). Updatable in place.",
				Required:    true,
			},
			"sp_entity_id": schema.StringAttribute{
				Description: "Service provider entity ID: the audience the IdP puts in its assertions. Updatable in place.",
				Required:    true,
			},
			"idp_entity_id": schema.StringAttribute{
				Description: "Identity provider entity ID: the issuer of its assertions. Updatable in place.",
				Required:    true,
			},
			"idp_certificates": schema.ListAttribute{
				Description: "The IdP's public signing certificates, as PEM or bare base64 DER. One or two (two allow rotation). Updatable in place.",
				Required:    true,
				ElementType: types.StringType,
			},
			"idp_sign_on_url": schema.StringAttribute{
				Description: "The IdP's single sign-on URL, where BeyondTrust sends authentication requests. Updatable in place.",
				Required:    true,
			},
			"idp_binding_type": schema.StringAttribute{
				Description: "SAML binding used to send authentication requests to the IdP: 'Post' or 'Redirect'. Defaults to 'Post', as the admin console does. Updatable in place.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(samlapi.BindingPost),
			},
			"domain_name": schema.StringAttribute{
				Description: "Email domain whose users must sign in through this provider. Leave empty (the default) to keep SAML optional, so password sign-in keeps working. Setting it enforces SAML for that domain: a misconfigured provider then locks those users out of interactive sign-in, including admins, until the domain is cleared or the provider deleted with an API token. Updatable in place.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
			},
			"force_authentication": schema.BoolAttribute{
				Description: "Whether sign-ins started from BeyondTrust ask the IdP to re-prompt for credentials (SAML ForceAuthn). Omit to inherit the organization's setting. Updatable in place.",
				Optional:    true,
			},
			"id": schema.StringAttribute{
				Description: "The provider id (UUID) assigned by the auth service.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Description: "The organization (UUID) that owns the provider, taken from the caller's token.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"acs_url": schema.StringAttribute{
				Description: "The assertion consumer service URL to give the IdP: https://login.<domain>/saml2/<id>/Acs. Known after create, and fixed for the life of the provider. Derived, not returned by the API: the login host is api_url's host with its leading 'api.' replaced by 'login.', the format the admin console uses. Confirmed for the commercial cloud; the GovCloud mapping (api.gov. to login.gov.) follows the same rule but is unverified. Null when the login host cannot be derived from api_url.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *SamlProviderResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = c
}

// ValidateConfig applies the auth service's rules at plan time, and warns when domain_name
// is set because that turns SAML from optional into enforced.
func (r *SamlProviderResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data SamlProviderResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	for attr, v := range map[string]types.String{
		"provider_name": data.ProviderName,
		"sp_entity_id":  data.SPEntityID,
		"idp_entity_id": data.IdPEntityID,
	} {
		if knownString(v) && strings.TrimSpace(v.ValueString()) == "" {
			resp.Diagnostics.AddAttributeError(path.Root(attr), "Value must not be empty", attr+" must not be empty.")
		}
	}

	if knownString(data.IdPSignOnURL) && !isHTTPSURL(data.IdPSignOnURL.ValueString()) {
		resp.Diagnostics.AddAttributeError(
			path.Root("idp_sign_on_url"),
			"Invalid sign-on URL",
			"idp_sign_on_url must be an absolute https URL.",
		)
	}

	if knownString(data.IdPBindingType) {
		if b := data.IdPBindingType.ValueString(); b != samlapi.BindingPost && b != samlapi.BindingRedirect {
			resp.Diagnostics.AddAttributeError(
				path.Root("idp_binding_type"),
				"Invalid binding type",
				fmt.Sprintf("idp_binding_type must be %q or %q, got %q.", samlapi.BindingPost, samlapi.BindingRedirect, b),
			)
		}
	}

	if !data.IdPCertificates.IsNull() && !data.IdPCertificates.IsUnknown() {
		if n := len(data.IdPCertificates.Elements()); n < minIdpCertificates || n > maxIdpCertificates {
			resp.Diagnostics.AddAttributeError(
				path.Root("idp_certificates"),
				"Wrong number of certificates",
				fmt.Sprintf("idp_certificates must hold %d or %d certificates, got %d.", minIdpCertificates, maxIdpCertificates, n),
			)
		}
	}

	if knownString(data.DomainName) && data.DomainName.ValueString() != "" {
		resp.Diagnostics.AddAttributeWarning(
			path.Root("domain_name"),
			"SAML will be enforced for this domain",
			fmt.Sprintf("Users with an @%s email will have to sign in through this provider, and password sign-in stops working for them. "+
				"If the provider is misconfigured they cannot sign in interactively, admins included, until domain_name is cleared or the provider is deleted with an API token (the restriction is checked at sign-in, so password sign-in returns at once). "+
				"Prove a sign-in works with domain_name empty, and keep an API token that can manage SAML providers, before setting it.", data.DomainName.ValueString()),
		)
	}
}

func (r *SamlProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SamlProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, diags := r.buildRequest(ctx, &data, nil)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var created samlapi.CreateResponse
	if err := r.client.Post(ctx, samlapi.CollectionPath(r.client), nil, body, &created); err != nil {
		resp.Diagnostics.AddError("Error Creating SAML Provider", err.Error())
		return
	}
	if created.Provider.ID == "" {
		resp.Diagnostics.AddError("Error Creating SAML Provider", "The auth service returned no provider id.")
		return
	}

	resp.Diagnostics.Append(r.applyProvider(ctx, &data, created.Provider)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SamlProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SamlProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	p, found, err := r.fetch(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading SAML Provider", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(r.applyProvider(ctx, &data, p)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SamlProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SamlProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := data.ID.ValueString()

	// The PUT replaces piiRegion too, which the resource does not manage. Read the stored
	// value first and send it back unchanged, so an update never clears it.
	current, found, err := r.fetch(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating SAML Provider", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Error Updating SAML Provider", fmt.Sprintf("SAML provider %s no longer exists.", id))
		return
	}

	body, diags := r.buildRequest(ctx, &data, current.PiiRegion)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A successful update returns no provider, so read it back afterwards.
	if err := r.client.Put(ctx, samlapi.ItemPath(r.client, id), nil, body, nil); err != nil {
		resp.Diagnostics.AddError("Error Updating SAML Provider", err.Error())
		return
	}

	updated, found, err := r.fetch(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading SAML Provider After Update", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Error Reading SAML Provider After Update", fmt.Sprintf("SAML provider %s was not found after update.", id))
		return
	}

	resp.Diagnostics.Append(r.applyProvider(ctx, &data, updated)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SamlProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SamlProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Delete(ctx, samlapi.ItemPath(r.client, data.ID.ValueString()), nil)
	if err != nil && !samlapi.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting SAML Provider", err.Error())
	}
}

func (r *SamlProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import by provider id; Read fills in everything else from the API.
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// fetch reads one provider. The auth service has no get-by-id endpoint, so it lists the
// organization's providers and picks the one with this id.
func (r *SamlProviderResource) fetch(ctx context.Context, id string) (samlapi.Provider, bool, error) {
	var list samlapi.ListResponse
	if err := r.client.Get(ctx, samlapi.ListPath(r.client), nil, &list); err != nil {
		return samlapi.Provider{}, false, err
	}
	p, found := list.Find(id)
	return p, found, nil
}

// buildRequest assembles the create/update body from the plan. piiRegion is passed through
// from the stored provider on update, and is nil on create.
func (r *SamlProviderResource) buildRequest(ctx context.Context, data *SamlProviderResourceModel, piiRegion *string) (samlapi.Request, diag.Diagnostics) {
	var diags diag.Diagnostics

	var certs []string
	diags.Append(data.IdPCertificates.ElementsAs(ctx, &certs, false)...)

	var force *bool
	if !data.ForceAuthentication.IsNull() && !data.ForceAuthentication.IsUnknown() {
		v := data.ForceAuthentication.ValueBool()
		force = &v
	}

	return samlapi.Request{
		OrganizationID:              r.client.SiteID,
		ProviderName:                data.ProviderName.ValueString(),
		ServiceProviderEntityID:     data.SPEntityID.ValueString(),
		ServiceProviderCertificates: []string{},
		IdentityProviderEntityID:    data.IdPEntityID.ValueString(),
		IdentityProviderCerts:       certs,
		IdentityProviderBindingType: data.IdPBindingType.ValueString(),
		IdentityProviderSignOnURL:   data.IdPSignOnURL.ValueString(),
		DomainName:                  data.DomainName.ValueString(),
		PiiRegion:                   piiRegion,
		ForceAuthentication:         force,
	}, diags
}

// applyProvider copies the API's view of a provider into the model.
func (r *SamlProviderResource) applyProvider(ctx context.Context, data *SamlProviderResourceModel, p samlapi.Provider) diag.Diagnostics {
	var diags diag.Diagnostics

	data.ID = types.StringValue(p.ID)
	data.OrganizationID = types.StringValue(p.OrganizationID)
	data.ProviderName = types.StringValue(p.ProviderName)
	data.SPEntityID = types.StringValue(p.ServiceProviderEntityID)
	data.IdPEntityID = types.StringValue(p.IdentityProviderEntityID)
	data.IdPSignOnURL = types.StringValue(p.IdentityProviderSignOnURL)
	data.IdPBindingType = types.StringValue(p.IdentityProviderBindingType)
	data.DomainName = types.StringValue(p.DomainName)

	certs := p.IdentityProviderCerts
	if certs == nil {
		certs = []string{}
	}
	list, d := types.ListValueFrom(ctx, types.StringType, certs)
	diags.Append(d...)
	data.IdPCertificates = list

	if p.ForceAuthentication == nil {
		data.ForceAuthentication = types.BoolNull()
	} else {
		data.ForceAuthentication = types.BoolValue(*p.ForceAuthentication)
	}

	if acs, ok := samlapi.ACSURL(r.client.BaseURL, p.ID); ok {
		data.ACSURL = types.StringValue(acs)
	} else {
		data.ACSURL = types.StringNull()
	}

	return diags
}

func knownString(v types.String) bool {
	return !v.IsNull() && !v.IsUnknown()
}

func isHTTPSURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != ""
}
