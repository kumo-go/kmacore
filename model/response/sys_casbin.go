package response

import (
	"github.com/kumo-group/kmadmin/model/request"
)

type PolicyPathResponse struct {
	Paths []request.CasbinInfo `json:"paths"`
}
