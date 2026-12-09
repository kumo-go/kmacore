package initialize

import (
	_ "github.com/kumo-group/kmadmin/source/media"
	_ "github.com/kumo-group/kmadmin/source/system"
)

func init() {
	// do nothing,only import source package so that inits can be registered
}
