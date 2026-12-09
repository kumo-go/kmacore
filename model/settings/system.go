package settings

import (
	"github.com/kumo-go/kmacore/config"
)

// 配置文件结构体
type System struct {
	Config config.Server `json:"config"`
}
