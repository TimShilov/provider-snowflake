package role

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the namespaced role resource group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("snowflake_account_role", func(r *ujconfig.Resource) {
		r.ShortGroup = "role"
		r.Kind = "AccountRole"
	})
}
