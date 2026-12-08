package service

import (
	"github.com/kumo-group/kmadmin/service/example"
	"github.com/kumo-group/kmadmin/service/media"
	"github.com/kumo-group/kmadmin/service/system"
)

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SystemServiceGroup  system.ServiceGroup
	ExampleServiceGroup example.ServiceGroup
	MediaServiceGroup   media.ServiceGroup
}
