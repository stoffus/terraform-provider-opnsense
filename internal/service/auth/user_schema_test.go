package auth

import (
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
	"testing"
)

func TestUserUpdatePreservesUnmanagedCredentials(t *testing.T) {
	m := userModel{Name: types.StringValue("ha"), Description: types.StringValue("HA"), Privileges: types.SetValueMust(types.StringType, nil), Disabled: types.BoolValue(false), Shell: types.StringValue("")}
	b, err := json.Marshal(m.payload(false))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"password", "apikeys", "group_memberships", "otp_seed", "authorizedkeys"} {
		if strings.Contains(string(b), field) {
			t.Fatalf("update contains unmanaged field %s", field)
		}
	}
	if m.payload(true).ScrambledPassword != "1" {
		t.Fatal("new account must have a scrambled password")
	}
}
