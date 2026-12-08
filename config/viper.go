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
	"errors"
	"fmt"
	"os"

	"github.com/kumo-go/kutils/status"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Load reads a configuration file and unmarshals its contents into conf.
func Load(path string, conf *Server) (*viper.Viper, status.Status) {
	if path == "" {
		return nil, status.InvalidArgumentErrorf("configuration file path is empty")
	}
	if conf == nil {
		return nil, status.InvalidArgumentErrorf("configuration destination is nil")
	}

	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, status.NotFoundErrorf(
				"configuration file %q not found: %v", path, err,
			)
		}
		return nil, status.InternalErrorf(
			"failed to read configuration file %q: %v", path, err,
		)
	}

	// Unmarshal into a temporary value to avoid partially modifying conf.
	var result Server
	if err := v.Unmarshal(&result); err != nil {
		return nil, status.InvalidArgumentErrorf(
			"failed to unmarshal configuration file %q: %v", path, err,
		)
	}

	*conf = result
	return v, status.OkStatus()
}

// LoadFiles tries configuration files in the specified order.
// It returns after the first file is successfully loaded and unmarshaled.
// No configuration merging is performed.
func LoadFiles(paths []string, conf *Server) (*viper.Viper, status.Status) {
	if len(paths) == 0 {
		return nil, status.InvalidArgumentErrorf(
			"configuration file list is empty",
		)
	}
	if conf == nil {
		return nil, status.InvalidArgumentErrorf(
			"configuration destination is nil",
		)
	}

	var lastStatus status.Status

	for _, path := range paths {
		v, st := Load(path, conf)
		if st.OK() {
			return v, st
		}

		lastStatus = st
	}

	return nil, status.NewStatus(
		lastStatus.Code(),
		fmt.Sprintf(
			"failed to load any configuration file from %v: %s",
			paths,
			lastStatus.Message(),
		),
	)
}

// Reload reloads the configuration file associated with v.
// It does not unmarshal the configuration into a destination.
func Reload(v *viper.Viper) status.Status {
	if v == nil {
		return status.InvalidArgumentErrorf("viper instance is nil")
	}

	if err := v.ReadInConfig(); err != nil {
		return status.InternalErrorf(
			"failed to reload configuration file %q: %v",
			v.ConfigFileUsed(),
			err,
		)
	}

	return status.OkStatus()
}

// Serialize writes the configuration into a YAML file.
func Serialize(path string, conf *Server) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}
	if conf == nil {
		return status.InvalidArgumentErrorf(
			"configuration source is nil",
		)
	}

	data, err := yaml.Marshal(conf)
	if err != nil {
		return status.InternalErrorf(
			"failed to serialize configuration: %v", err,
		)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return status.InternalErrorf(
			"failed to write configuration file %q: %v", path, err,
		)
	}

	return status.OkStatus()
}

func CreateDefaultConf(path string) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf("configuration path is empty")
	}

	_, err := os.Stat(path)
	if err == nil {
		return status.OkStatus()
	}

	if !errors.Is(err, os.ErrNotExist) {
		return status.InternalErrorf("check configuration file %q: %v", path, err)
	}

	conf := Server{}
	return Serialize(path, &conf)
}
