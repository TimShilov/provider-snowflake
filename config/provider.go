package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"

	clusterdb "github.com/TimShilov/provider-snowflake/config/cluster/database"
	clustergrant "github.com/TimShilov/provider-snowflake/config/cluster/grant"
	clusterrole "github.com/TimShilov/provider-snowflake/config/cluster/role"
	clusterschema "github.com/TimShilov/provider-snowflake/config/cluster/schema"
	clusteruser "github.com/TimShilov/provider-snowflake/config/cluster/user"
	clusterwarehouse "github.com/TimShilov/provider-snowflake/config/cluster/warehouse"
	nsdb "github.com/TimShilov/provider-snowflake/config/namespaced/database"
	nsgrant "github.com/TimShilov/provider-snowflake/config/namespaced/grant"
	nsrole "github.com/TimShilov/provider-snowflake/config/namespaced/role"
	nsschema "github.com/TimShilov/provider-snowflake/config/namespaced/schema"
	nsuser "github.com/TimShilov/provider-snowflake/config/namespaced/user"
	nswarehouse "github.com/TimShilov/provider-snowflake/config/namespaced/warehouse"
)

const (
	resourcePrefix = "snowflake"
	modulePath     = "github.com/TimShilov/provider-snowflake"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// GetProvider returns provider configuration
func GetProvider() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("snowflake.crossplane.io"),
		ujconfig.WithIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		clusterdb.Configure,
		clusterschema.Configure,
		clusterwarehouse.Configure,
		clusterrole.Configure,
		clusteruser.Configure,
		clustergrant.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}

// GetProviderNamespaced returns the namespaced provider configuration
func GetProviderNamespaced() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithRootGroup("snowflake.m.crossplane.io"),
		ujconfig.WithIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		),
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "crossplane-system",
		}))

	for _, configure := range []func(provider *ujconfig.Provider){
		nsdb.Configure,
		nsschema.Configure,
		nswarehouse.Configure,
		nsrole.Configure,
		nsuser.Configure,
		nsgrant.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
