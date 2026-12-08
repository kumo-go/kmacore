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

type Media struct {
	ChunkDir    string `mapstructure:"chunk-dir" json:"chunk-dir" yaml:"chunk-dir"`             // 分片暂存目录
	MaxFileSize int64  `mapstructure:"max-file-size" json:"max-file-size" yaml:"max-file-size"` // 单文件最大字节,0=不限
	SessionTTL  int    `mapstructure:"session-ttl" json:"session-ttl" yaml:"session-ttl"`       // 会话过期小时数(清理用)
}
