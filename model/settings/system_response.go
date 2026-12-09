package settings

import "github.com/kumo-go/kmacore/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
