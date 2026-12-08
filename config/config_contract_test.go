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
	"bytes"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestShippedServerConfigsMatchSchema(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		kubernetes bool
	}{
		{name: "default", path: "../config.yaml"},
		{name: "docker", path: "../config.docker.yaml"},
		{name: "kubernetes", path: "../../deploy/kubernetes/server/kma-server-configmap.yaml", kubernetes: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := os.ReadFile(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if tt.kubernetes {
				var manifest struct {
					Data map[string]string `yaml:"data"`
				}
				if err := yaml.Unmarshal(content, &manifest); err != nil {
					t.Fatal(err)
				}
				embedded, ok := manifest.Data["config.yaml"]
				if !ok || len(bytes.TrimSpace([]byte(embedded))) == 0 {
					t.Fatal("Kubernetes ConfigMap 缺少非空 data.config.yaml")
				}
				content = []byte(embedded)
			}

			decoder := yaml.NewDecoder(bytes.NewReader(content))
			decoder.KnownFields(true)
			var cfg Server
			if err := decoder.Decode(&cfg); err != nil {
				t.Fatalf("配置模板与 config.Server 不一致: %v", err)
			}
		})
	}
}
