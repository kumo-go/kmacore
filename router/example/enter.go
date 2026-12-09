package example

import (
	api "github.com/kumo-group/kmadmin/api/v1"
)

type RouterGroup struct {
	CustomerRouter
}

var (
	exaCustomerApi = api.ApiGroupApp.ExampleApiGroup.CustomerApi
)
