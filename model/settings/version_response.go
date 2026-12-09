package settings

import (
	"github.com/kumo-go/kmacore/model/authorization"
	dictionary "github.com/kumo-go/kmacore/model/dictionary"
)

// ExportVersionResponse 导出版本响应结构体
type ExportVersionResponse struct {
	Version      VersionInfo                 `json:"version"`      // 版本信息
	Menus        []authorization.SysBaseMenu `json:"menus"`        // 菜单数据，直接复用SysBaseMenu
	Apis         []authorization.SysApi      `json:"apis"`         // API数据，直接复用SysApi
	Dictionaries []dictionary.SysDictionary  `json:"dictionaries"` // 字典数据，直接复用SysDictionary
}
