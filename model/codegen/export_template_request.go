package codegen

import (
	"time"

	"github.com/kumo-go/kmacore/model/common"
)

type SysExportTemplateSearch struct {
	SysExportTemplate
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	common.PageInfo
}
