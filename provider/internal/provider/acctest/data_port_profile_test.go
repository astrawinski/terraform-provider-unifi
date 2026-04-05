package acctest

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDataPortProfile_default(t *testing.T) {
	AcceptanceTest(t, AcceptanceTestCase{
		VersionConstraint: "< 7.4",
		// TODO: CheckDestroy: ,
		Steps: []resource.TestStep{
			{
				Config: testAccDataPortProfileConfig_default,
				Check:  resource.ComposeTestCheckFunc(),
			},
		},
	})
}

const testAccDataPortProfileConfig_default = `
resource "unifi_port_profile" "test" {
  name                  = "tfacc-port-profile"
  forward               = "native"
  native_networkconf_id = "644aaf2615375b0ad29eb9df"
}

data "unifi_port_profile" "default" {
  name       = unifi_port_profile.test.name
  depends_on = [unifi_port_profile.test]
}
`
