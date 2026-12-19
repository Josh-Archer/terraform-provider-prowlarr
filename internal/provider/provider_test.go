package provider

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"prowlarr": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()

	if v := os.Getenv("PROWLARR_URL"); v == "" {
		t.Skip("PROWLARR_URL must be set for acceptance tests")
	}

	if v := os.Getenv("PROWLARR_API_KEY"); v == "" {
		t.Skip("PROWLARR_API_KEY must be set for acceptance tests")
	}
}

const testUnauthorizedProvider = `
provider "prowlarr" {
	url = "http://localhost:9696"
	api_key = "ErrorAPIKey"
	extra_headers = [
		{
			name = "testName"
			value = "testValue"
		}
	]
  }
`

// testAccCheckResourceDisappears deletes the remote object behind resourceName
// directly through the Prowlarr API, simulating an out-of-band deletion.
// Pair it with ExpectNonEmptyPlan to assert the provider drops the object from
// state on the next refresh and plans to recreate it instead of failing.
func testAccCheckResourceDisappears(resourceName, apiPath string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceName)
		}

		req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/v1/%s/%s", os.Getenv("PROWLARR_URL"), apiPath, rs.Primary.ID), nil)
		if err != nil {
			return err
		}

		req.Header.Set("X-Api-Key", os.Getenv("PROWLARR_API_KEY"))

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("out-of-band delete of %s returned HTTP %d", resourceName, resp.StatusCode)
		}

		return nil
	}
}
