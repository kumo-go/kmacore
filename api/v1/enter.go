package v1

import (
	"github.com/kumo-go/kmacore/api/v1/example"
	"github.com/kumo-go/kmacore/api/v1/media"
	"github.com/kumo-go/kmacore/api/v1/system"
)

var ApiGroupApp = new(ApiGroup)

type ApiGroup struct {
	SystemApiGroup  system.ApiGroup
	ExampleApiGroup example.ApiGroup
	MediaApiGroup   media.ApiGroup
}
