package request

import (
	"github.com/kumo-group/kmadmin/model/common"
	"github.com/kumo-group/kmadmin/model/system"
)

type SysApiTokenSearch struct {
	system.SysApiToken
	common.PageInfo
	Status *bool `json:"status" form:"status"`
}
