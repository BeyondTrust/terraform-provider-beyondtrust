# Auth service resources

Terraform resources for the BeyondTrust **auth** service, managed against the
operator's admin site at `/site/{site-id}/platform/auth`.

## `beyondtrust_auth_workload_identity`

Manages an OIDC issuer trust config ("workload identity") used for workload identity
federation — e.g. letting a GitHub Actions pipeline or an AWS workload exchange its OIDC
token for a BeyondTrust token.

### Behavior

- **CRUD targets the admin site** (the provider's configured `site_id`), via
  `POST/GET/PUT/DELETE /site/{admin-site}/platform/auth/workload-identities[/{id}]`.
- The resource's **`site_id`** is the site the identity *grants access to* — any site in
  the organization. It defaults to the provider's site when omitted.
- **Immutable** fields (`service_name`, `issuer_url`, `idp_category`) carry
  `RequiresReplace`: changing one destroys and recreates the resource. The API also rejects
  such a change with a 400 as a backstop.
- **Mutable** fields (`site_id`, `conditions`, `description`, `scope_level`,
  `registered_scopes`) are updated in place. Changing `site_id` moves the identity to the new
  site, keeping its id.
- The resource manages **one site**. On the wire it sends a one-element `sites[]`, which on
  update converges the identity onto exactly that site. If sites are bound out of band, plans
  warn, and the next apply that updates the resource removes them.
- **Import** by identity id: `terraform import beyondtrust_auth_workload_identity.example <identityId>`.

### Validation (plan-time)

- `idp_category` must be one of `GitHubActions`, `AzureEntra`, `Custom`.
- `registered_scopes` must be non-empty.
- `conditions` values: non-empty, ≤256 chars, at most one `*` and only as the final character.
- For `GitHubActions`: condition keys are restricted to the GitHub allowlist (which includes
  `aud`), values may contain only letters, numbers and `: / - _ . * @`, and the `sub` value
  must start with `repo:<owner>/<repo>` (any `*` must come after the slash).

### Notes

- Org-admin role is **not** a resource attribute. It is derived server-side by the auth service from
  the registered scopes and the access site, so there is nothing to manage here.

See `examples/resources/beyondtrust_auth_workload_identity/` for usage.

## `beyondtrust_auth_saml_provider`

Manages a SAML identity provider for the organization, so its users can sign in through an
external IdP (Auth0, Okta, Entra and so on).

### SAML provider behavior

- **CRUD targets the admin site** (the provider's configured `site_id`), via
  `POST /SAMLProvider`, `PUT` and `DELETE /SAMLProvider/{id}`, and `GET /SAMLProviders` under
  `/site/{admin-site}/platform/auth`. The caller needs org admin.
- **The organization is never configured.** The auth service takes it from the caller's token;
  the resource sends the admin site id only because the API model requires the field.
- **Reads list and filter.** There is no get-by-id endpoint, so Read lists the organization's
  providers (the first page holds up to 200) and picks this one by id. A provider that is gone is
  removed from state.
- **Every attribute is updatable in place**, and a PUT replaces them all. `piiRegion`, which the
  resource does not manage, is read first and sent back unchanged so an update never clears it.
- **`acs_url`** is derived after create: `https://login.<domain>/saml2/<id>/Acs`, the format the
  admin console shows, with the login host taken from `api_url` (`api.` becomes `login.`). The API
  does not return it, so this is derived. It is confirmed for the commercial cloud; GovCloud
  (`login.gov.`) follows the same rule but is unverified. It never changes for the life of the provider. Wiring an IdP therefore takes two
  applies; see the example.
- **Nothing secret is stored.** IdP certificates are public. SP certificates are not exposed: the
  sign-in path does not use them and the update API cannot change them.
- **Import** by provider id: `terraform import beyondtrust_auth_saml_provider.example <providerId>`.

### SAML provider validation (plan-time)

- `provider_name`, `sp_entity_id` and `idp_entity_id` must not be empty.
- `idp_certificates` must hold one or two certificates.
- `idp_sign_on_url` must be an absolute https URL.
- `idp_binding_type` must be `Post` (the default) or `Redirect`.
- Setting `domain_name` is allowed but warns: it enforces SAML for that email domain, so a
  misconfigured provider locks those users out of interactive sign-in, admins included. The
  restriction is checked at sign-in, so clearing `domain_name` or deleting the provider with an API
  token restores password sign-in at once.

See `examples/resources/beyondtrust_auth_saml_provider/` for usage.

## `beyondtrust_auth_workload_identity` (data source)

Reads an existing workload identity, by `id` or by `service_name`. Service names are unique
per site, not per organization, so a name lookup is made on `site_id`, which defaults to the
provider's site. `scope_level` and `registered_scopes` describe the access on that site, and
`sites` lists every binding. See `examples/data-sources/beyondtrust_auth_workload_identity/`.

### Acceptance tests

Workload-identity endpoints require an org-admin caller operating against the org's **admin
site**, which has its own dedicated credentials (separate from the normal-site credentials the
secrets tests use). Set `BEYONDTRUST_ADMIN_SITE_ID` and `BEYONDTRUST_ADMIN_ACCESS_TOKEN` (in
addition to the base `BEYONDTRUST_*` vars) to run them; they are skipped when those are unset.
