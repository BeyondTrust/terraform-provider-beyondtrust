// Package wiapi holds the wire types and paths of the auth service's workload-identity API,
// shared by the beyondtrust_auth_workload_identity resource and data source.
package wiapi

import (
	"errors"
	"regexp"
	"strings"

	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/client"
)

// Request is the create/update body. Site access is sent as sites[] rather than the flat
// siteId/registeredScopes/scopeLevel fields: it is the shape the auth service supports going
// forward, and on update it converges the identity onto exactly the sites listed, so a site
// change is an in-place update.
type Request struct {
	ServiceName string              `json:"serviceName"`
	IssuerURL   string              `json:"issuerUrl"`
	IdpCategory string              `json:"idpCategory"`
	Sites       []SiteInput         `json:"sites"`
	Conditions  map[string][]string `json:"conditions"`
	Description string              `json:"description"`
}

// SiteInput is one element of Request.Sites: a site and that site's access.
type SiteInput struct {
	SiteID           string   `json:"siteId"`
	RegisteredScopes []string `json:"registeredScopes"`
	ScopeLevel       string   `json:"scopeLevel"`
}

// Issuer is a workload identity as the auth service returns it. Per-site access lives in
// Sites; the service's flat siteId/registeredScopes/scopeLevel fields are populated only for
// an identity with exactly one binding, so they are not decoded.
type Issuer struct {
	IdentityID     string              `json:"identityId"`
	ServiceName    string              `json:"serviceName"`
	IssuerURL      string              `json:"issuerUrl"`
	IdpCategory    string              `json:"idpCategory"`
	OrganizationID string              `json:"organizationId"`
	Conditions     map[string][]string `json:"conditions"`
	Description    string              `json:"description"`
	Sites          []Site              `json:"sites"`
}

// Site is one of an identity's site bindings.
type Site struct {
	SiteID           string   `json:"siteId"`
	RegisteredScopes []string `json:"registeredScopes"`
	ScopeLevel       string   `json:"scopeLevel"`
}

// Envelope is the { "issuer": {...} } wrapper returned by create, get and update.
type Envelope struct {
	Issuer Issuer `json:"issuer"`
}

// SiteFor returns the binding for siteID, or the first binding when none matches (or siteID is
// empty), and false when the identity has no bindings at all.
func (i Issuer) SiteFor(siteID string) (Site, bool) {
	for _, s := range i.Sites {
		if strings.EqualFold(s.SiteID, siteID) {
			return s, true
		}
	}
	if len(i.Sites) == 0 {
		return Site{}, false
	}
	return i.Sites[0], true
}

// CollectionPath is the workload-identity collection on the provider's admin site.
func CollectionPath(c *client.Client) string {
	return c.BuildAuthPath("/workload-identities")
}

// The path helpers below append raw segments: the client sets them on url.URL.Path, which is
// escaped when the request is built, so escaping here would double-encode. Callers pass ids
// and service names the API restricts to characters that need no escaping (UUIDs, and the
// ServiceNamePattern below), so a segment can never contain '/'.

// ItemPath addresses one workload identity by its identity id.
func ItemPath(c *client.Client, identityID string) string {
	return c.BuildAuthPath("/workload-identities/" + identityID)
}

// ByNamePath addresses the workload identity bound to siteID under serviceName. Service names
// are unique per site, not per organization, so a name lookup always names its site.
func ByNamePath(c *client.Client, siteID, serviceName string) string {
	return c.BuildAuthPath("/workload-identities/site/" + siteID + "/" + serviceName)
}

// ServiceNamePattern is the auth service's rule for service names.
var ServiceNamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// IsNotFound reports whether err is (or wraps) a 404 from the API client.
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		return apiErr.IsNotFound()
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "404") || strings.Contains(msg, "not found")
}
