package audit

import "github.com/kumo-go/kmacore/kgorm"
import "github.com/kumo-go/kmacore/model/identity"

type SysLoginLog struct {
	kgorm.KMA_MODEL
	Username     string           `json:"username" gorm:"column:username;comment:用户名"`
	Ip           string           `json:"ip" gorm:"column:ip;comment:请求ip"`
	Status       bool             `json:"status" gorm:"column:status;comment:登录状态"`
	ErrorMessage string           `json:"errorMessage" gorm:"column:error_message;comment:错误信息"`
	Agent        string           `json:"agent" gorm:"column:agent;comment:代理"`
	UserID       uint             `json:"userId" gorm:"column:user_id;comment:用户id"`
	User         identity.SysUser `json:"user" form:"-" gorm:"foreignKey:UserID"` // 登录用户(Preload 填充);form:"-" 阻止 gin 查询绑定递归进 SysUser
}
