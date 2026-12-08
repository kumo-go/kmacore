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

import (
	"strings"

	"gorm.io/gorm/logger"
)

type DsnProvider interface {
	Dsn() string
}

// Embedded structs can be flattened into the parent level,
// preserving the original structure of the configuration file.
// See the Go Playground example: https://go.dev/play/p/KIcuhqEoxmY

// GeneralDB is also used directly by Pgsql and Mysql.
type GeneralDB struct {
	Prefix          string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`                                  // Database table prefix
	Port            string `mapstructure:"port" json:"port" yaml:"port"`                                        // Database port
	Config          string `mapstructure:"config" json:"config" yaml:"config"`                                  // Advanced configuration
	Dbname          string `mapstructure:"db-name" json:"db-name" yaml:"db-name"`                               // Database name
	Username        string `mapstructure:"username" json:"username" yaml:"username"`                            // Database username
	Password        string `mapstructure:"password" json:"password" yaml:"password"`                            // Database password
	Path            string `mapstructure:"path" json:"path" yaml:"path"`                                        // Database path
	Engine          string `mapstructure:"engine" json:"engine" yaml:"engine" default:"InnoDB"`                 // Database engine; defaults to InnoDB
	LogMode         string `mapstructure:"log-mode" json:"log-mode" yaml:"log-mode"`                            // Whether to enable GORM global logging
	MaxIdleConns    int    `mapstructure:"max-idle-conns" json:"max-idle-conns" yaml:"max-idle-conns"`          // Maximum number of idle connections
	MaxOpenConns    int    `mapstructure:"max-open-conns" json:"max-open-conns" yaml:"max-open-conns"`          // Maximum number of open connections
	ConnMaxLifetime int    `mapstructure:"conn-max-lifetime" json:"conn-max-lifetime" yaml:"conn-max-lifetime"` // Maximum connection reuse time, in seconds
	Singular        bool   `mapstructure:"singular" json:"singular" yaml:"singular"`                            // Whether to disable plural table names globally; true enables this setting
}

func (c GeneralDB) LogLevel() logger.LogLevel {
	switch strings.ToLower(c.LogMode) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Info
	}
}

type SpecializedDB struct {
	Type      string `mapstructure:"type" json:"type" yaml:"type"`
	AliasName string `mapstructure:"alias-name" json:"alias-name" yaml:"alias-name"`
	GeneralDB `yaml:",inline" mapstructure:",squash"`
	Disable   bool `mapstructure:"disable" json:"disable" yaml:"disable"`
}
