package service

import (
	"github.com/kumo-go/kmacore/service/example"
	"github.com/kumo-go/kmacore/service/media"
	"github.com/kumo-go/kmacore/service/system"
)

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SystemServiceGroup  system.ServiceGroup
	ExampleServiceGroup example.ServiceGroup
	MediaServiceGroup   media.ServiceGroup
}
