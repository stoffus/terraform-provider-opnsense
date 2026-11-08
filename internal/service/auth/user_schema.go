package auth

import (
	"context"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var userOpts = api.ReqOpts{AddEndpoint: "/auth/user/add", GetEndpoint: "/auth/user/get", UpdateEndpoint: "/auth/user/set", DeleteEndpoint: "/auth/user/del", Monad: "user"}

type userModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Privileges  types.Set    `tfsdk:"privileges"`
	Disabled    types.Bool   `tfsdk:"disabled"`
	Shell       types.String `tfsdk:"shell"`
}

// Only managed fields are sent: updates must not overwrite passwords, keys, or group memberships.
type userPayload struct {
	Name              string              `json:"name"`
	Description       string              `json:"descr"`
	Privileges        api.SelectedMapList `json:"priv"`
	Disabled          string              `json:"disabled"`
	Shell             api.SelectedMap     `json:"shell"`
	ScrambledPassword string              `json:"scrambled_password,omitempty"`
}

func userSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages a local API service account. Creation scrambles the login password; this resource never reads or stores that password. Existing API keys and other unmanaged user settings are preserved on updates.",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "User UUID.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":        schema.StringAttribute{Required: true, MarkdownDescription: "Unique login name. Changing it replaces the account.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), MarkdownDescription: "Full name or description. Defaults to an empty string."},
			"privileges":  schema.SetAttribute{Required: true, ElementType: types.StringType, MarkdownDescription: "Privilege identifiers explicitly granted to this account."},
			"disabled":    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), MarkdownDescription: "Whether the account is disabled. Defaults to `false`."},
			"shell":       schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), MarkdownDescription: "Login shell. Defaults to an empty string (no shell for non-root users)."},
		}}
}
func (m userModel) payload(create bool) *userPayload {
	p := &userPayload{Name: m.Name.ValueString(), Description: m.Description.ValueString(), Disabled: "0", Shell: api.SelectedMap(m.Shell.ValueString())}
	for _, v := range m.Privileges.Elements() {
		p.Privileges = append(p.Privileges, v.(types.String).ValueString())
	}
	if m.Disabled.ValueBool() {
		p.Disabled = "1"
	}
	if create {
		p.ScrambledPassword = "1"
	}
	return p
}
func (m *userModel) fromAPI(ctx context.Context, p *userPayload) {
	m.Name = types.StringValue(p.Name)
	m.Description = types.StringValue(p.Description)
	m.Disabled = types.BoolValue(p.Disabled == "1")
	m.Shell = types.StringValue(string(p.Shell))
	m.Privileges, _ = types.SetValueFrom(ctx, types.StringType, []string(p.Privileges))
}
