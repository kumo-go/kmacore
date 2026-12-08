package identity

import (
	"github.com/kumo-go/kmacore/model/common"
)

type SysApiTokenSearch struct {
	SysApiToken
	common.PageInfo
	Status *bool `json:"status" form:"status"`
}
