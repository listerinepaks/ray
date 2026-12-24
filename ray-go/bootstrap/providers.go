package bootstrap

import (
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/database"
	"github.com/goravel/framework/log"
	"github.com/goravel/framework/route"
	"github.com/goravel/framework/validation"
	"github.com/goravel/framework/view"
	"github.com/goravel/gin"
	"github.com/goravel/sqlite"
)

func Providers() []foundation.ServiceProvider {
	return []foundation.ServiceProvider{
		&log.ServiceProvider{}, &validation.ServiceProvider{}, &view.ServiceProvider{},
		&database.ServiceProvider{}, &sqlite.ServiceProvider{}, &route.ServiceProvider{}, &gin.ServiceProvider{},
	}
}
