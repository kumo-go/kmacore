package router

import (
	"github.com/kumo-group/kmadmin/router/example"
	"github.com/kumo-group/kmadmin/router/media"
	"github.com/kumo-group/kmadmin/router/system"
)

var RouterGroupApp = new(RouterGroup)

type RouterGroup struct {
	System  system.RouterGroup
	Example example.RouterGroup
	Media   media.RouterGroup
}
