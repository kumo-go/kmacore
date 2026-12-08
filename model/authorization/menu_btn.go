package authorization

import "github.com/kumo-go/kmacore/kgorm"

type SysBaseMenuBtn struct {
	kgorm.KMA_MODEL
	Name          string `json:"name" gorm:"comment:按钮关键key"`
	Desc          string `json:"desc" gorm:"按钮备注"`
	SysBaseMenuID uint   `json:"sysBaseMenuID" gorm:"comment:菜单ID"`
}
