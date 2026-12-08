package request

import (
	"github.com/kumo-group/kmadmin/model/common"
	"github.com/kumo-group/kmadmin/model/system"
)

type SysOperationRecordSearch struct {
	system.SysOperationRecord
	common.PageInfo
}
