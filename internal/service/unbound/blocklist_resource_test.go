package unbound_test

import (
	"fmt"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"testing"
)

func blocklistConfig(description string, enabled bool) string {
	return fmt.Sprintf(`
resource "opnsense_unbound_blocklist" "test" {
 description = %q
 enabled = %t
 source_networks = ["192.0.2.254/32"]
 domains = ["example.invalid"]
 wildcard_domains = ["example.invalid"]
}
`, description, enabled)
}
func TestAccUnboundBlocklist(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.AccPreCheck(t) }, ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: blocklistConfig("Terraform acceptance only", false), Check: resource.TestCheckResourceAttr("opnsense_unbound_blocklist.test", "enabled", "false")},
			{ResourceName: "opnsense_unbound_blocklist.test", ImportState: true, ImportStateVerify: true},
			{Config: blocklistConfig("Terraform acceptance updated", true), Check: resource.TestCheckResourceAttr("opnsense_unbound_blocklist.test", "enabled", "true")},
		},
	})
}
