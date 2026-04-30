package schema

import ujconfig "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures the namespaced schema resource group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("snowflake_schema", func(r *ujconfig.Resource) {
		r.ShortGroup = "schema"
		r.Kind = "Schema"
		r.References["database"] = ujconfig.Reference{
			Type: "github.com/TimShilov/provider-snowflake/apis/namespaced/database/v1alpha1.Database",
		}
	})
}
