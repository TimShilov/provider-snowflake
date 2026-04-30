package database

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the namespaced database resource group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("snowflake_database", func(r *ujconfig.Resource) {
		r.ShortGroup = "database"
		r.Kind = "Database"
	})
}
