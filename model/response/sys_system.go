package response

import "github.com/kumo-group/kmadmin/core/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
