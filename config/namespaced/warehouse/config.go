package warehouse

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the namespaced warehouse resource group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("snowflake_warehouse", func(r *ujconfig.Resource) {
		r.ShortGroup = "warehouse"
		r.Kind = "Warehouse"
	})
}
