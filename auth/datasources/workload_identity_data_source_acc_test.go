//go:build acceptance
// +build acceptance

package datasources_test

import (
	"fmt"
	"testing"

	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/acctest"
	_ "github.com/beyondtrust/terraform-provider-beyondtrust/internal/provider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkloadIdentityDataSource_byNameAndID(t *testing.T) {
	// Skip unless admin-site creds are configured; see auth/README.md.
	acctest.PreCheckAdmin(t)

	adminCfg, err := acctest.LoadAdminTestConfig()
	if err != nil {
		t.Fatalf("Failed to load admin test config: %v", err)
	}

	serviceName := acctest.RandomFolderName()
	const (
		res    = "beyondtrust_auth_workload_identity.test"
		byName = "data.beyondtrust_auth_workload_identity.by_name"
		byID   = "data.beyondtrust_auth_workload_identity.by_id"
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckAdmin(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: adminCfg.ProviderConfig() + fmt.Sprintf(`
resource "beyondtrust_auth_workload_identity" "test" {
  service_name      = %[1]q
  issuer_url        = "https://token.actions.githubusercontent.com"
  idp_category      = "GitHubActions"
  registered_scopes = ["admin"]
  description       = "data source lookup"
  conditions = {
    sub = ["repo:myorg/myrepo:ref:refs/heads/main"]
  }
}

data "beyondtrust_auth_workload_identity" "by_name" {
  service_name = beyondtrust_auth_workload_identity.test.service_name
}

data "beyondtrust_auth_workload_identity" "by_id" {
  id = beyondtrust_auth_workload_identity.test.id
}
`, serviceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(byName, "id", res, "id"),
					resource.TestCheckResourceAttrPair(byName, "site_id", res, "site_id"),
					resource.TestCheckResourceAttr(byName, "idp_category", "GitHubActions"),
					resource.TestCheckResourceAttr(byName, "description", "data source lookup"),
					resource.TestCheckResourceAttr(byName, "registered_scopes.#", "1"),
					resource.TestCheckResourceAttr(byName, "registered_scopes.0", "admin"),
					resource.TestCheckResourceAttr(byName, "sites.#", "1"),

					resource.TestCheckResourceAttrPair(byID, "service_name", res, "service_name"),
					resource.TestCheckResourceAttrPair(byID, "site_id", res, "site_id"),
					resource.TestCheckResourceAttrPair(byID, "organization_id", res, "organization_id"),
					resource.TestCheckResourceAttr(byID, "conditions.sub.0", "repo:myorg/myrepo:ref:refs/heads/main"),
					resource.TestCheckResourceAttr(byID, "sites.0.registered_scopes.0", "admin"),
				),
			},
		},
	})
}
