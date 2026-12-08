// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package config

type Server struct {
	JWT       JWT     `mapstructure:"jwt" json:"jwt" yaml:"jwt"`
	Zap       Zap     `mapstructure:"zap" json:"zap" yaml:"zap"`
	Redis     Redis   `mapstructure:"redis" json:"redis" yaml:"redis"`
	RedisList []Redis `mapstructure:"redis-list" json:"redis-list" yaml:"redis-list"`
	Mongo     Mongo   `mapstructure:"mongo" json:"mongo" yaml:"mongo"`
	Email     Email   `mapstructure:"email" json:"email" yaml:"email"`
	System    System  `mapstructure:"system" json:"system" yaml:"system"`

	// Auto-code generation
	AutoCode Autocode `mapstructure:"autocode" json:"autocode" yaml:"autocode"`

	// GORM database configuration
	Mysql    Mysql           `mapstructure:"mysql" json:"mysql" yaml:"mysql"`
	Mssql    Mssql           `mapstructure:"mssql" json:"mssql" yaml:"mssql"`
	Pgsql    Pgsql           `mapstructure:"pgsql" json:"pgsql" yaml:"pgsql"`
	Oracle   Oracle          `mapstructure:"oracle" json:"oracle" yaml:"oracle"`
	Sqlite   Sqlite          `mapstructure:"sqlite" json:"sqlite" yaml:"sqlite"`
	Dm       Dm              `mapstructure:"dm" json:"dm" yaml:"dm"`
	Kingbase Kingbase        `mapstructure:"kingbase" json:"kingbase" yaml:"kingbase"`
	DBList   []SpecializedDB `mapstructure:"db-list" json:"db-list" yaml:"db-list"`

	// Object storage configuration
	Local        Local        `mapstructure:"local" json:"local" yaml:"local"`
	Qiniu        Qiniu        `mapstructure:"qiniu" json:"qiniu" yaml:"qiniu"`
	AliyunOSS    AliyunOSS    `mapstructure:"aliyun-oss" json:"aliyun-oss" yaml:"aliyun-oss"`
	HuaWeiObs    HuaWeiObs    `mapstructure:"hua-wei-obs" json:"hua-wei-obs" yaml:"hua-wei-obs"`
	TencentCOS   TencentCOS   `mapstructure:"tencent-cos" json:"tencent-cos" yaml:"tencent-cos"`
	AwsS3        AwsS3        `mapstructure:"aws-s3" json:"aws-s3" yaml:"aws-s3"`
	CloudflareR2 CloudflareR2 `mapstructure:"cloudflare-r2" json:"cloudflare-r2" yaml:"cloudflare-r2"`
	Minio        Minio        `mapstructure:"minio" json:"minio" yaml:"minio"`

	Media Media `mapstructure:"media" json:"media" yaml:"media"`

	DiskList []DiskList `mapstructure:"disk-list" json:"disk-list" yaml:"disk-list"`

	// Cross-origin resource sharing (CORS) configuration
	Cors CORS `mapstructure:"cors" json:"cors" yaml:"cors"`

	// Model Context Protocol (MCP) configuration
	MCP MCP `mapstructure:"mcp" json:"mcp" yaml:"mcp"`

	// Application identity (static log fields: node, app_id, env)
	App App `mapstructure:"app" json:"app" yaml:"app"`

	AppKey string `mapstructure:"app-key" json:"app-key" yaml:"app-key"`
}
