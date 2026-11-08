package unbound

import (
	"context"
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var blocklistOpts = api.ReqOpts{AddEndpoint: "/unbound/settings/add_dnsbl", GetEndpoint: "/unbound/settings/get_dnsbl", UpdateEndpoint: "/unbound/settings/set_dnsbl", DeleteEndpoint: "/unbound/settings/del_dnsbl", ReconfigureEndpoint: "/unbound/service/dnsbl", Monad: "blocklist"}

type blocklistModel struct {
	ID             types.String `tfsdk:"id"`
	Description    types.String `tfsdk:"description"`
	Enabled        types.Bool   `tfsdk:"enabled"`
	SourceNetworks types.Set    `tfsdk:"source_networks"`
	Domains        types.Set    `tfsdk:"domains"`
	Wildcards      types.Set    `tfsdk:"wildcard_domains"`
	NXDomain       types.Bool   `tfsdk:"return_nxdomain"`
}
type blocklistPayload struct {
	Description    string              `json:"description"`
	Enabled        string              `json:"enabled"`
	SourceNetworks api.SelectedMapList `json:"source_nets"`
	Domains        api.SelectedMapList `json:"blocklists"`
	Wildcards      api.SelectedMapList `json:"wildcards"`
	NXDomain       string              `json:"nxdomain"`
}

func blocklistSchema() schema.Schema {
	empty := setdefault.StaticValue(types.SetValueMust(types.StringType, nil))
	return schema.Schema{MarkdownDescription: "Manages an individual Unbound DNS blocklist policy (OPNsense 25.7.8+). Source networks restrict the policy to selected clients. Changes apply through the DNSBL service. Use lifecycle ignore_changes for enabled when another system owns the runtime toggle.", Attributes: map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true, MarkdownDescription: "Policy UUID.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"description":      schema.StringAttribute{Required: true, MarkdownDescription: "Policy description, also used for naming in Home Assistant."},
		"enabled":          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), MarkdownDescription: "Whether the policy is enabled. Defaults to `true`."},
		"source_networks":  schema.SetAttribute{Required: true, ElementType: types.StringType, MarkdownDescription: "Source IP addresses or CIDR prefixes. An empty set applies to all clients."},
		"domains":          schema.SetAttribute{Optional: true, Computed: true, Default: empty, ElementType: types.StringType, MarkdownDescription: "Exact domains to block. Defaults to an empty set."},
		"wildcard_domains": schema.SetAttribute{Optional: true, Computed: true, Default: empty, ElementType: types.StringType, MarkdownDescription: "Domains whose subdomains are also blocked. Defaults to an empty set."},
		"return_nxdomain":  schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), MarkdownDescription: "Whether to return NXDOMAIN for blocked queries. Defaults to `true`."},
	}}
}
func blocklistSet(s types.Set) api.SelectedMapList {
	r := api.SelectedMapList{}
	for _, v := range s.Elements() {
		r = append(r, v.(types.String).ValueString())
	}
	return r
}
func (m blocklistModel) payload() *blocklistPayload {
	p := &blocklistPayload{Description: m.Description.ValueString(), Enabled: "0", NXDomain: "0", SourceNetworks: blocklistSet(m.SourceNetworks), Domains: blocklistSet(m.Domains), Wildcards: blocklistSet(m.Wildcards)}
	if m.Enabled.ValueBool() {
		p.Enabled = "1"
	}
	if m.NXDomain.ValueBool() {
		p.NXDomain = "1"
	}
	return p
}
func (m *blocklistModel) fromAPI(ctx context.Context, p *blocklistPayload) {
	m.Description = types.StringValue(p.Description)
	m.Enabled = types.BoolValue(p.Enabled == "1")
	m.NXDomain = types.BoolValue(p.NXDomain == "1")
	m.SourceNetworks, _ = types.SetValueFrom(ctx, types.StringType, []string(p.SourceNetworks))
	m.Domains, _ = types.SetValueFrom(ctx, types.StringType, []string(p.Domains))
	m.Wildcards, _ = types.SetValueFrom(ctx, types.StringType, []string(p.Wildcards))
}
