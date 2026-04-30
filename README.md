# Provider Snowflake

Provider Snowflake is a [Crossplane](https://crossplane.io/) provider built with
[Upjet](https://github.com/crossplane/upjet) for managing Snowflake resources.
It exposes XRM-conformant managed resources for the Snowflake API.

## Supported Resources

- **Database** (`database.snowflake.crossplane.io`)
- **Schema** (`schema.snowflake.crossplane.io`)
- **Warehouse** (`warehouse.snowflake.crossplane.io`)
- **AccountRole** (`role.snowflake.crossplane.io`)
- **User** (`user.snowflake.crossplane.io`)
- **GrantPrivilegesToAccountRole** (`grant.snowflake.crossplane.io`)

## Getting Started

Install the provider:

```console
kubectl crossplane install provider xpkg.upbound.io/timshilov/provider-snowflake:latest
```

Configure authentication by creating a `ProviderConfig` with your Snowflake credentials. See `examples/providerconfig/` for reference.

## Developing

Run code-generation pipeline:
```console
go run cmd/generator/main.go "$PWD"
```

Run against a Kubernetes cluster:

```console
make run
```

Build, push, and install:

```console
make all
```

Build binary:

```console
make build
```

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/TimShilov/provider-snowflake/issues).
