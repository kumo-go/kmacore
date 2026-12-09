package codegen

import (
	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/codegen"
)

type AutoCodeService struct{}

type Database interface {
	GetDB(businessDB string) (data []codegen.Db, err error)
	GetTables(businessDB string, dbName string) (data []codegen.Table, err error)
	GetColumn(businessDB string, tableName string, dbName string) (data []codegen.Column, err error)
}

func (autoCodeService *AutoCodeService) Database(businessDB string) Database {

	if businessDB == "" {
		switch global.KMA_CONFIG.System.DbType {
		case "mysql":
			return AutoCodeMysql
		case "pgsql":
			return AutoCodePgsql
		case "mssql":
			return AutoCodeMssql
		case "oracle":
			return AutoCodeOracle
		case "sqlite":
			return AutoCodeSqlite
		case "dm":
			return AutoCodeOracle
		case "kingbase":
			return AutoCodePgsql
		default:
			return AutoCodeMysql
		}
	} else {
		for _, info := range global.KMA_CONFIG.DBList {
			if info.AliasName == businessDB {
				switch info.Type {
				case "mysql":
					return AutoCodeMysql
				case "mssql":
					return AutoCodeMssql
				case "pgsql":
					return AutoCodePgsql
				case "oracle":
					return AutoCodeOracle
				case "sqlite":
					return AutoCodeSqlite
				case "dm":
					return AutoCodeOracle
				case "kingbase":
					return AutoCodePgsql
				default:
					return AutoCodeMysql
				}
			}
		}
		return AutoCodeMysql
	}

}
