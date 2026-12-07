package datasources

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/beyondtrust/terraform-provider-beyondtrust/auth/internal/wiapi"
	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/client"
)

var (
	_ datasource.DataSource                   = &WorkloadIdentityDataSource{}
	_ datasource.DataSourceWithValidateConfig = &WorkloadIdentityDataSource{}
)

func NewWorkloadIdentityDataSource() datasource.DataSource {
	return &WorkloadIdentityDataSource{}
}

// WorkloadIdentityDataSource reads a workload identity by id, or by service name on a site.
type WorkloadIdentityDataSource struct {
	client *client.Client
}

type WorkloadIdentityDataSourceModel struct {
	ID               types.String `tfsdk:"id"`
	ServiceName      types.String `tfsdk:"service_name"`
	SiteID           types.String `tfsdk:"site_id"`
	IssuerURL        types.String `tfsdk:"issuer_url"`
	IdpCategory      types.String `tfsdk:"idp_category"`
	OrganizationID   types.String `tfsdk:"organization_id"`
	Conditions       types.Map    `tfsdk:"conditions"`
	Description      types.String `tfsdk:"description"`
	ScopeLevel       types.String `tfsdk:"scope_level"`
	RegisteredScopes types.List   `tfsdk:"registered_scopes"`
	Sites            types.List   `tfsdk:"sites"`
}

var siteObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"site_id":           types.StringType,
	"scope_level":       types.StringType,
	"registered_scopes": types.ListType{ElemType: types.StringType},
}}

func (d *WorkloadIdentityDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auth_workload_identity"
}

func (d *WorkloadIdentityDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads an existing workload identity (OIDC issuer trust config) from the BeyondTrust auth service, " +
			"either by its id or by its service name on a site. Set exactly one of `id` or `service_name`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The identity id (UUID) to look up. Conflicts with `service_name`.",
				Optional:    true,
				Computed:    true,
			},
			"service_name": schema.StringAttribute{
				Description: "The service name to look up. Service names are unique per site, so the lookup is made on `site_id`. Conflicts with `id`.",
				Optional:    true,
				Computed:    true,
			},
			"site_id": schema.StringAttribute{
				Description: "With `service_name`: the site (UUID) to look the name up on; defaults to the provider's configured site. " +
					"`scope_level` and `registered_scopes` describe the identity's access on this site. " +
					"With `id`: set to the identity's site when it is bound to exactly one, and null otherwise (see `sites`).",
				Optional: true,
				Computed: true,
			},
			"issuer_url": schema.StringAttribute{
				Description: "OIDC issuer URL (the token 'iss' claim).",
				Computed:    true,
			},
			"idp_category": schema.StringAttribute{
				Description: "Identity provider category: GitHubActions, AzureEntra or Custom.",
				Computed:    true,
			},
			"organization_id": schema.StringAttribute{
				Description: "The organization (UUID) that owns this workload identity.",
				Computed:    true,
			},
			"conditions": schema.MapAttribute{
				Description: "Claim constraints evaluated against the incoming token: claim key to allowed values.",
				Computed:    true,
				ElementType: types.ListType{ElemType: types.StringType},
			},
			"description": schema.StringAttribute{
				Description: "Free-form description.",
				Computed:    true,
			},
			"scope_level": schema.StringAttribute{
				Description: "Scope level on `site_id`: 'site' or 'org'. Null when `site_id` is.",
				Computed:    true,
			},
			"registered_scopes": schema.ListAttribute{
				Description: "Product scopes granted on `site_id`. Null when `site_id` is.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"sites": schema.ListNestedAttribute{
				Description: "Every site the identity is bound to, each with its own access.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"site_id": schema.StringAttribute{
							Description: "The site (UUID).",
							Computed:    true,
						},
						"scope_level": schema.StringAttribute{
							Description: "Scope level on this site: 'site' or 'org'.",
							Computed:    true,
						},
						"registered_scopes": schema.ListAttribute{
							Description: "Product scopes granted on this site.",
							Computed:    true,
							ElementType: types.StringType,
						},
					},
				},
			},
		},
	}
}

func (d *WorkloadIdentityDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.client = c
}

func (d *WorkloadIdentityDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var data WorkloadIdentityDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateLookup(data, &resp.Diagnostics)
}

// validateLookup enforces exactly one of id / service_name, and site_id only with service_name.
// Unknown values are let through: they are checked again once known.
func validateLookup(data WorkloadIdentityDataSourceModel, diags *diag.Diagnostics) {
	hasID := !data.ID.IsNull()
	hasName := !data.ServiceName.IsNull()

	switch {
	case hasID && hasName:
		diags.AddAttributeError(path.Root("service_name"),
			"Conflicting lookup attributes",
			"Set either id or service_name, not both.")
	case !hasID && !hasName:
		diags.AddError(
			"Missing lookup attribute",
			"Set id, or service_name (optionally with site_id), to look up a workload identity.")
	}

	if hasID && !data.SiteID.IsNull() {
		diags.AddAttributeError(path.Root("site_id"),
			"site_id is only used with service_name",
			"An id identifies the workload identity on its own; remove site_id, or look up by service_name instead.")
	}

	if hasName && !data.ServiceName.IsUnknown() && !wiapi.ServiceNamePattern.MatchString(data.ServiceName.ValueString()) {
		diags.AddAttributeError(path.Root("service_name"),
			"Invalid service_name",
			"service_name may contain only letters, numbers, dots, underscores and hyphens.")
	}
}

func (d *WorkloadIdentityDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data WorkloadIdentityDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identityID := data.ID.ValueString()
	lookupSite := ""

	if data.ID.IsNull() {
		lookupSite = data.SiteID.ValueString()
		if data.SiteID.IsNull() {
			lookupSite = d.client.SiteID
		}
		serviceName := data.ServiceName.ValueString()

		// The by-name response describes only the binding on lookupSite. It resolves the id;
		// the read by id below returns the identity with every site.
		var byName wiapi.Envelope
		if err := d.client.Get(ctx, wiapi.ByNamePath(d.client, lookupSite, serviceName), nil, &byName); err != nil {
			if wiapi.IsNotFound(err) {
				resp.Diagnostics.AddError("Workload Identity Not Found",
					fmt.Sprintf("No workload identity named %q on site %s.", serviceName, lookupSite))
				return
			}
			resp.Diagnostics.AddError("Error Reading Workload Identity", err.Error())
			return
		}
		identityID = byName.Issuer.IdentityID
	}

	var env wiapi.Envelope
	if err := d.client.Get(ctx, wiapi.ItemPath(d.client, identityID), nil, &env); err != nil {
		if wiapi.IsNotFound(err) {
			resp.Diagnostics.AddError("Workload Identity Not Found",
				fmt.Sprintf("No workload identity with id %s.", identityID))
			return
		}
		resp.Diagnostics.AddError("Error Reading Workload Identity", err.Error())
		return
	}

	resp.Diagnostics.Append(applyIdentity(ctx, &data, env.Issuer, lookupSite)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// applyIdentity fills the model from iss. The flat site fields describe the binding on
// lookupSite when given (a name lookup), and otherwise the identity's only binding, if it has
// exactly one.
func applyIdentity(ctx context.Context, data *WorkloadIdentityDataSourceModel, iss wiapi.Issuer, lookupSite string) diag.Diagnostics {
	var diags diag.Diagnostics

	data.ID = types.StringValue(iss.IdentityID)
	data.ServiceName = types.StringValue(iss.ServiceName)
	data.IssuerURL = types.StringValue(iss.IssuerURL)
	data.IdpCategory = types.StringValue(iss.IdpCategory)
	data.OrganizationID = types.StringValue(iss.OrganizationID)
	data.Description = types.StringValue(iss.Description)

	conditions, d := types.MapValueFrom(ctx, types.ListType{ElemType: types.StringType}, iss.Conditions)
	diags.Append(d...)
	data.Conditions = conditions

	sites := make([]attr.Value, 0, len(iss.Sites))
	for _, s := range iss.Sites {
		scopes, d := types.ListValueFrom(ctx, types.StringType, s.RegisteredScopes)
		diags.Append(d...)
		obj, d := types.ObjectValue(siteObjectType.AttrTypes, map[string]attr.Value{
			"site_id":           types.StringValue(s.SiteID),
			"scope_level":       types.StringValue(s.ScopeLevel),
			"registered_scopes": scopes,
		})
		diags.Append(d...)
		sites = append(sites, obj)
	}
	siteList, d := types.ListValue(siteObjectType, sites)
	diags.Append(d...)
	data.Sites = siteList

	data.SiteID = types.StringNull()
	data.ScopeLevel = types.StringNull()
	data.RegisteredScopes = types.ListNull(types.StringType)

	var site *wiapi.Site
	if lookupSite != "" {
		// Kept as given rather than taken from the binding: a configured value must come back
		// unchanged, and the API may spell the UUID in another case.
		data.SiteID = types.StringValue(lookupSite)
		for i := range iss.Sites {
			if strings.EqualFold(iss.Sites[i].SiteID, lookupSite) {
				site = &iss.Sites[i]
			}
		}
	} else if len(iss.Sites) == 1 {
		site = &iss.Sites[0]
		data.SiteID = types.StringValue(site.SiteID)
	}

	if site != nil {
		data.ScopeLevel = types.StringValue(site.ScopeLevel)
		scopes, d := types.ListValueFrom(ctx, types.StringType, site.RegisteredScopes)
		diags.Append(d...)
		data.RegisteredScopes = scopes
	}

	return diags
}
