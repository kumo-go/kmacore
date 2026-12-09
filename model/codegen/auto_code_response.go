package codegen

import (
	"github.com/kumo-go/kmacore/model/authorization"
	"github.com/kumo-go/kmacore/model/dictionary"
)

type Db struct {
	Database string `json:"database" gorm:"column:database"`
}

type Table struct {
	TableName string `json:"tableName" gorm:"column:table_name"`
}

type Column struct {
	DataType      string `json:"dataType" gorm:"column:data_type"`
	ColumnName    string `json:"columnName" gorm:"column:column_name"`
	DataTypeLong  string `json:"dataTypeLong" gorm:"column:data_type_long"`
	ColumnComment string `json:"columnComment" gorm:"column:column_comment"`
	PrimaryKey    bool   `json:"primaryKey" gorm:"column:primary_key"`
}

type PluginInfo struct {
	PluginName   string                      `json:"pluginName"`
	PluginType   string                      `json:"pluginType"` // web, server, full
	Apis         []authorization.SysApi      `json:"apis"`
	Menus        []authorization.SysBaseMenu `json:"menus"`
	Dictionaries []dictionary.SysDictionary  `json:"dictionaries"`
}
