package auth

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/browningluke/opnsense-go/pkg/api"
	clientauth "github.com/browningluke/opnsense-go/pkg/auth"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"net/url"
)

type apiKeyModel struct {
	ID       types.String `tfsdk:"id"`
	Username types.String `tfsdk:"username"`
	Key      types.String `tfsdk:"key"`
	Secret   types.String `tfsdk:"secret"`
}
type apiKeyResource struct{ client *api.Client }

var _ resource.ResourceWithConfigure = &apiKeyResource{}
var _ resource.ResourceWithImportState = &apiKeyResource{}

func newAPIKeyResource() resource.Resource { return &apiKeyResource{} }
func (r *apiKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auth_api_key"
}
func (r *apiKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generates an API key for an existing local user. The secret is available only on creation and is retained in Terraform state. Protect the state backend. To rotate, replace this resource. Import uses the base64-encoded key ID from search_api_key; an imported secret is unavailable and remains null.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Base64-encoded API key identifier.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"username": schema.StringAttribute{Required: true, MarkdownDescription: "Owner's login name. Changing it replaces the key.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"key":      schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "API key used as the HTTP Basic username.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"secret":   schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "API secret, returned only on creation. Null after import.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		}}
}
func (r *apiKeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	r.client, ok = req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected client", fmt.Sprintf("Expected *api.Client, got %T", req.ProviderData))
	}
}
func (r *apiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m apiKeyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := api.Call(r.client, ctx, api.RPCOpts{BaseEndpoint: "/auth/user/add_api_key", Method: "POST", PathParameters: []string{url.PathEscape(m.Username.ValueString())}}, &clientauth.AddApiKeyResult{})
	if err != nil {
		resp.Diagnostics.AddError("API key creation failed", err.Error())
		return
	}
	if result.Result != "ok" || result.Key == "" || result.Secret == "" {
		resp.Diagnostics.AddError("API key creation failed", "OPNsense did not return a successful key/secret pair.")
		return
	}
	m.ID = types.StringValue(base64.StdEncoding.EncodeToString([]byte(result.Key)))
	m.Key = types.StringValue(result.Key)
	m.Secret = types.StringValue(result.Secret)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *apiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m apiKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Explicitly disable pagination so a key beyond the first page is not treated as deleted.
	result, err := api.Call(r.client, ctx, api.RPCOpts{BaseEndpoint: "/auth/user/search_api_key", Method: "POST", BodyParameters: map[string]interface{}{"current": 1, "rowCount": -1}}, &clientauth.GetAllApiKeysResult{})
	if err != nil {
		resp.Diagnostics.AddError("API key read failed", err.Error())
		return
	}
	if result.Total > len(result.Rows) {
		resp.Diagnostics.AddError("Incomplete API key response", "OPNsense returned a partial key list; refusing to assume the key was deleted.")
		return
	}
	for _, key := range result.Rows {
		if key.Id == m.ID.ValueString() {
			m.Username = types.StringValue(key.Username)
			m.Key = types.StringValue(key.Key)
			resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}
func (r *apiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("API keys are immutable", "Replace the resource to rotate its credentials.")
}
func (r *apiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m apiKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := api.Call(r.client, ctx, api.RPCOpts{BaseEndpoint: "/auth/user/del_api_key", Method: "POST", PathParameters: []string{url.PathEscape(m.ID.ValueString())}}, &api.ActionResult{})
	if err != nil {
		resp.Diagnostics.AddError("API key deletion failed", err.Error())
		return
	}
	if result.Result != "deleted" && result.Result != "not found" {
		resp.Diagnostics.AddError("API key deletion failed", "OPNsense did not confirm deletion.")
	}
}
func (r *apiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := base64.StdEncoding.DecodeString(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid key ID", "Import the base64-encoded ID from search_api_key.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("secret"), types.StringNull())...)
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
