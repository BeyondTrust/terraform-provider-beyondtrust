// Package samlapi holds the wire types and paths of the auth service's SAML provider API,
// used by the beyondtrust_auth_saml_provider resource.
package samlapi

import (
	"errors"
	"net/url"
	"strings"

	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/client"
)

// Binding types the auth service accepts for identityProviderBindingType.
const (
	BindingRedirect = "Redirect"
	BindingPost     = "Post"
)

// Request is the create (POST) and update (PUT) body. The auth service treats a PUT as a full
// replace of the fields it updates, so every managed field is always sent.
//
// OrganizationID is required by the API's model binding but ignored on create: the service
// overwrites it with the caller's organization from the token. The resource sends the
// provider's admin site id, which is the organization id, so practitioners never supply it.
type Request struct {
	OrganizationID              string   `json:"organizationId"`
	ProviderName                string   `json:"providerName"`
	ServiceProviderEntityID     string   `json:"serviceProviderEntityId"`
	ServiceProviderCertificates []string `json:"serviceProviderCertificates"`
	IdentityProviderEntityID    string   `json:"identityProviderEntityId"`
	IdentityProviderCerts       []string `json:"identityProviderCertificates"`
	IdentityProviderBindingType string   `json:"identityProviderBindingType"`
	IdentityProviderSignOnURL   string   `json:"identityProviderSignOnUrl"`
	DomainName                  string   `json:"domainName"`
	// PiiRegion is not managed by the resource. Update carries the stored value through
	// unchanged, because a PUT that omitted it would clear a region set elsewhere.
	PiiRegion           *string `json:"piiRegion"`
	ForceAuthentication *bool   `json:"forceAuthentication"`
}

// Provider is a SAML provider as the auth service returns it.
type Provider struct {
	ID                          string   `json:"id"`
	OrganizationID              string   `json:"organizationId"`
	ProviderName                string   `json:"providerName"`
	ServiceProviderEntityID     string   `json:"serviceProviderEntityId"`
	ServiceProviderCertificates []string `json:"serviceProviderCertificates"`
	IdentityProviderEntityID    string   `json:"identityProviderEntityId"`
	IdentityProviderCerts       []string `json:"identityProviderCertificates"`
	IdentityProviderBindingType string   `json:"identityProviderBindingType"`
	IdentityProviderSignOnURL   string   `json:"identityProviderSignOnUrl"`
	DomainName                  string   `json:"domainName"`
	PiiRegion                   *string  `json:"piiRegion"`
	ForceAuthentication         *bool    `json:"forceAuthentication"`
}

// CreateResponse is the body of a successful create.
type CreateResponse struct {
	Provider Provider `json:"provider"`
}

// ListResponse is the body of the list endpoint. The endpoint takes no paging parameters
// and returns the first page, which holds up to 200 providers.
type ListResponse struct {
	AuthProviders []Provider `json:"authProviders"`
}

// Find returns the provider with the given id, compared case-insensitively.
func (l ListResponse) Find(id string) (Provider, bool) {
	for _, p := range l.AuthProviders {
		if strings.EqualFold(p.ID, id) {
			return p, true
		}
	}
	return Provider{}, false
}

// ListPath is the list endpoint on the provider's admin site. The auth service has no
// get-by-id endpoint for SAML providers, so reads list and filter.
func ListPath(c *client.Client) string {
	return c.BuildAuthPath("/SAMLProviders")
}

// CollectionPath is the create endpoint.
func CollectionPath(c *client.Client) string {
	return c.BuildAuthPath("/SAMLProvider")
}

// ItemPath addresses one provider by its id (a UUID, so it needs no escaping).
func ItemPath(c *client.Client, providerID string) string {
	return c.BuildAuthPath("/SAMLProvider/" + providerID)
}

// ACSURL derives a provider's assertion consumer service URL from the API base URL, in the
// same format the BeyondTrust admin console shows: https://login.<domain>/saml2/<id>/Acs.
// The login host is the API host with its leading "api." replaced by "login.", so GovCloud
// (api.gov.beyondtrust.io) maps to login.gov.beyondtrust.io. It returns false when the API
// host does not start with "api.", since the login host cannot then be known.
func ACSURL(apiBaseURL, providerID string) (string, bool) {
	if providerID == "" {
		return "", false
	}
	u, err := url.Parse(apiBaseURL)
	if err != nil || u.Hostname() == "" {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if !strings.HasPrefix(host, "api.") {
		return "", false
	}
	return "https://login." + strings.TrimPrefix(host, "api.") + "/saml2/" + providerID + "/Acs", true
}

// IsNotFound reports whether err is (or wraps) a 404 from the API client.
func IsNotFound(err error) bool {
	var apiErr *client.APIError
	return errors.As(err, &apiErr) && apiErr.IsNotFound()
}
