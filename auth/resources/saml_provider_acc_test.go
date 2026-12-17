//go:build acceptance
// +build acceptance

package resources_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"regexp"
	"testing"
	"time"

	"github.com/beyondtrust/terraform-provider-beyondtrust/internal/acctest"
	_ "github.com/beyondtrust/terraform-provider-beyondtrust/internal/provider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const samlResourceName = "beyondtrust_auth_saml_provider.test"

var acsURLPattern = regexp.MustCompile(`^https://login\.[a-z0-9.-]+/saml2/[0-9a-fA-F-]{36}/Acs$`)

func TestAccSamlProviderResource_basicAndUpdate(t *testing.T) {
	// SAML providers are managed against the org admin site with org-admin credentials.
	acctest.PreCheckAdmin(t)

	adminCfg, err := acctest.LoadAdminTestConfig()
	if err != nil {
		t.Fatalf("Failed to load admin test config: %v", err)
	}

	name := "tf-acc-" + acctest.RandomFolderName()
	cert := selfSignedCertPEM(t)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckAdmin(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create. domain_name stays empty, so the test provider never enforces SAML for
			// anyone in the org.
			{
				Config: testAccSamlProviderConfig(adminCfg, name, cert, "null"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(samlResourceName, "provider_name", name),
					resource.TestCheckResourceAttr(samlResourceName, "idp_binding_type", "Post"),
					resource.TestCheckResourceAttr(samlResourceName, "domain_name", ""),
					resource.TestCheckNoResourceAttr(samlResourceName, "force_authentication"),
					resource.TestCheckResourceAttrSet(samlResourceName, "id"),
					resource.TestCheckResourceAttrSet(samlResourceName, "organization_id"),
					resource.TestCheckResourceAttrWith(samlResourceName, "acs_url", checkACSURL),
				),
			},
			// Update in place: a rename and an explicit ForceAuthn.
			{
				Config: testAccSamlProviderConfig(adminCfg, name+"-renamed", cert, "true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(samlResourceName, "provider_name", name+"-renamed"),
					resource.TestCheckResourceAttr(samlResourceName, "force_authentication", "true"),
				),
			},
			// Import by id.
			{
				ResourceName:      samlResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Import with an import block against the same config must plan a no-op.
			{
				Config:          testAccSamlProviderConfig(adminCfg, name+"-renamed", cert, "true"),
				ResourceName:    samlResourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
			},
		},
	})
}

// checkACSURL accepts an empty acs_url (an api_url the login host cannot be derived from) and
// otherwise requires the console's format.
func checkACSURL(v string) error {
	if v == "" || acsURLPattern.MatchString(v) {
		return nil
	}
	return fmt.Errorf("acs_url %q does not match %s", v, acsURLPattern)
}

func testAccSamlProviderConfig(cfg *acctest.TestConfig, name, cert, forceAuthn string) string {
	return cfg.ProviderConfig() + fmt.Sprintf(`
resource "beyondtrust_auth_saml_provider" "test" {
  provider_name        = %[1]q
  sp_entity_id         = "urn:beyondtrust:tf-acc:%[1]s"
  idp_entity_id        = "urn:tf-acc.example.com:%[1]s"
  idp_sign_on_url      = "https://tf-acc.example.com/sso"
  idp_certificates     = [%[2]q]
  force_authentication = %[3]s
}
`, name, cert, forceAuthn)
}

// selfSignedCertPEM makes a throwaway signing certificate, so the test needs no fixtures.
func selfSignedCertPEM(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "tf-acc-saml-idp"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
