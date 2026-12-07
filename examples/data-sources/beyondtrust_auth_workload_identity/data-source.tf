# Look up a workload identity by service name on the provider's site.
data "beyondtrust_auth_workload_identity" "github_ci" {
  service_name = "my-service"
}

# Service names are unique per site, so name another site to look one up there.
data "beyondtrust_auth_workload_identity" "eks" {
  service_name = "eks-workload"
  site_id      = "00000000-0000-0000-0000-000000000000"
}

# Or look one up by its identity id.
data "beyondtrust_auth_workload_identity" "by_id" {
  id = "11111111-1111-1111-1111-111111111111"
}

output "github_ci_scopes" {
  value = data.beyondtrust_auth_workload_identity.github_ci.registered_scopes
}

# Every site the identity is bound to, each with its own access.
output "eks_sites" {
  value = data.beyondtrust_auth_workload_identity.eks.sites
}
