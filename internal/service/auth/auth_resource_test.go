package auth_test

import (
	"fmt"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"testing"
)

func authConfig(description string) string {
	return fmt.Sprintf(`
resource "opnsense_auth_user" "test" {
 name = "tf-ha-key-acceptance"
 description = %q
 privileges = ["page-system-login-logout"]
}
resource "opnsense_auth_api_key" "test" {
 username = opnsense_auth_user.test.name
 depends_on = [opnsense_auth_user.test]
}
`, description)
}
func TestAccAuthServiceAccount(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.AccPreCheck(t) }, ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: authConfig("API account acceptance"), Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttrSet("opnsense_auth_api_key.test", "key"), resource.TestCheckResourceAttrSet("opnsense_auth_api_key.test", "secret"), resource.TestCheckResourceAttr("opnsense_auth_user.test", "disabled", "false"))},
			{ResourceName: "opnsense_auth_user.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_auth_api_key.test", ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"secret"}},
			{Config: authConfig("Updated account"), Check: resource.TestCheckResourceAttr("opnsense_auth_user.test", "description", "Updated account")},
		},
	})
}
