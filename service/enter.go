package service

import (
	"github.com/kumo-go/kmacore/service/authorization"
	"github.com/kumo-go/kmacore/service/codegen"
	"github.com/kumo-go/kmacore/service/example"
	"github.com/kumo-go/kmacore/service/media"
)

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SystemServiceGroup  authorization.ServiceGroup
	ExampleServiceGroup example.ServiceGroup
	MediaServiceGroup   media.ServiceGroup
	Codegen             codegen.ServiceGroup
}
