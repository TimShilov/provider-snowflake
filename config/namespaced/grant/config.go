package grant

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the namespaced grant resource group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("snowflake_grant_privileges_to_account_role", func(r *ujconfig.Resource) {
		r.ShortGroup = "grant"
		r.Kind = "PrivilegesToAccountRole"
		r.References["account_role_name"] = ujconfig.Reference{
			Type: "github.com/TimShilov/provider-snowflake/apis/namespaced/role/v1alpha1.AccountRole",
		}
	})
}
