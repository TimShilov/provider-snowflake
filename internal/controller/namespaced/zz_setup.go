// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	database "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/database/database"
	privilegestoaccountrole "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/grant/privilegestoaccountrole"
	providerconfig "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/providerconfig"
	accountrole "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/role/accountrole"
	schema "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/schema/schema"
	user "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/user/user"
	warehouse "github.com/TimShilov/provider-snowflake/internal/controller/namespaced/warehouse/warehouse"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		database.Setup,
		privilegestoaccountrole.Setup,
		providerconfig.Setup,
		accountrole.Setup,
		schema.Setup,
		user.Setup,
		warehouse.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		database.SetupGated,
		privilegestoaccountrole.SetupGated,
		providerconfig.SetupGated,
		accountrole.SetupGated,
		schema.SetupGated,
		user.SetupGated,
		warehouse.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
