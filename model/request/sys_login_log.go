package request

import (
	"github.com/kumo-group/kmadmin/model/common"
	"github.com/kumo-group/kmadmin/model/system"
)

type SysLoginLogSearch struct {
	system.SysLoginLog
	common.PageInfo
}
