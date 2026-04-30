package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// ExternalNameConfigs contains all external name configurations for this
// provider.
var ExternalNameConfigs = map[string]config.ExternalName{
	// snowflake_database import ID = database name
	"snowflake_database": config.NameAsIdentifier,

	// snowflake_schema import ID = "database_name"."schema_name"
	// The external name is the schema name; database is a parameter.
	"snowflake_schema": config.TemplatedStringAsIdentifier("name", `"{{ .parameters.database }}"."{{ .external_name }}"`),

	// snowflake_warehouse import ID = warehouse name
	"snowflake_warehouse": config.NameAsIdentifier,

	// snowflake_account_role import ID = role name
	"snowflake_account_role": config.NameAsIdentifier,

	// snowflake_user import ID = user name
	"snowflake_user": config.NameAsIdentifier,

	// snowflake_grant_privileges_to_account_role uses a complex pipe-delimited
	// composite ID managed by the provider; we source it from provider state.
	"snowflake_grant_privileges_to_account_role": config.IdentifierFromProvider,
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs and sets the version of those resources to v1beta1
// assuming they will be tested.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
