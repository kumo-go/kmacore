package initialize

import (
	"github.com/kumo-group/kmadmin/core/global"
)

func bizModel() error {
	db := global.KMA_DB
	err := db.AutoMigrate()
	if err != nil {
		return err
	}
	return nil
}
