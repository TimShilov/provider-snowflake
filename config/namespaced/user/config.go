package user

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the namespaced user resource group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("snowflake_user", func(r *ujconfig.Resource) {
		r.ShortGroup = "user"
		r.Kind = "User"
	})
}
