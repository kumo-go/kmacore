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

type App struct {
	Node  string `mapstructure:"node" json:"node" yaml:"node"`       // 节点标识
	AppID string `mapstructure:"app-id" json:"app-id" yaml:"app-id"` // 应用标识
	Env   string `mapstructure:"env" json:"env" yaml:"env"`          // 环境：dev/test/prod
}
