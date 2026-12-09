package ast

import (
	"path/filepath"

	"github.com/kumo-go/kmacore/global"
)

func init() {
	global.KMA_CONFIG.AutoCode.Root, _ = filepath.Abs("../../../")
	global.KMA_CONFIG.AutoCode.Server = "server"
}
