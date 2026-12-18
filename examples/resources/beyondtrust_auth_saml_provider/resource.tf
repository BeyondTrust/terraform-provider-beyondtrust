# SAML sign-in through an Auth0 application. The provider's site_id must be the
# organization's admin site, and the caller needs org admin.
#
# The ACS URL only exists once the provider does, so wiring an IdP takes two
# applies: the first creates both sides, then set var.pathfinder_acs_url from
# the acs_url output and apply again to finish the IdP side.

variable "pathfinder_acs_url" {
  type    = string
  default = "" # empty on the first apply
}

resource "auth0_client" "pathfinder" {
  name      = "Pathfinder"
  app_type  = "regular_web"
  callbacks = var.pathfinder_acs_url == "" ? [] : [var.pathfinder_acs_url]

  addons {
    samlp {
      audience    = "urn:beyondtrust:pathfinder:my-org"
      recipient   = var.pathfinder_acs_url
      destination = var.pathfinder_acs_url
    }
  }
}

# Auth0 signs SAML responses with the tenant's signing key, not a per-client
# key, so read the certificates from the tenant: the current key, plus the next
# one when Auth0 has one staged, so a key rotation doesn't break sign-in.
# (Reading signing keys needs the read:signing_keys scope.)
data "auth0_signing_keys" "tenant" {}

locals {
  auth0_saml_certs = concat(
    [for k in data.auth0_signing_keys.tenant.signing_keys : k.cert if k.current],
    [for k in data.auth0_signing_keys.tenant.signing_keys : k.cert if k.next && !k.current],
  )
}

resource "beyondtrust_auth_saml_provider" "auth0" {
  provider_name    = "Auth0"
  sp_entity_id     = "urn:beyondtrust:pathfinder:my-org"
  idp_entity_id    = "urn:my-tenant.us.auth0.com"
  idp_sign_on_url  = "https://my-tenant.us.auth0.com/samlp/${auth0_client.pathfinder.client_id}"
  idp_certificates = slice(local.auth0_saml_certs, 0, min(2, length(local.auth0_saml_certs)))

  # Leave domain_name unset: SAML stays optional and password sign-in keeps
  # working. Setting it enforces SAML for that email domain.
}

output "pathfinder_acs_url" {
  value = beyondtrust_auth_saml_provider.auth0.acs_url
}
