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

package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-go/kutils/status"
	"gopkg.in/yaml.v3"
)

var (
	bootstrapFileMu sync.RWMutex
	bootStrapFile   string
	metadata        *Metadata
)

func setBootstrapFile(path string) {
	bootstrapFileMu.Lock()
	defer bootstrapFileMu.Unlock()

	bootStrapFile = path
}

func GetBootstrapFile() string {
	bootstrapFileMu.RLock()
	defer bootstrapFileMu.RUnlock()

	return bootStrapFile
}

// HasBootstrap reports whether bootstrap initialization has completed.
func HasBootstrap() bool {
	bootstrapFileMu.RLock()
	defer bootstrapFileMu.RUnlock()

	return metadata != nil && !metadata.BootstrapTime.IsZero()
}

// GetAPIKey returns the bootstrap API key.
func GetAPIKey() string {
	bootstrapFileMu.RLock()
	defer bootstrapFileMu.RUnlock()

	if metadata == nil {
		return ""
	}

	return metadata.APIKey
}

// GetPID returns the process ID recorded in bootstrap metadata.
func GetPID() int {
	bootstrapFileMu.RLock()
	defer bootstrapFileMu.RUnlock()

	if metadata == nil {
		return -1
	}

	return metadata.PID
}

// GetBootstrapTime returns the time when bootstrap initialization completed.
func GetBootstrapTime() time.Time {
	bootstrapFileMu.RLock()
	defer bootstrapFileMu.RUnlock()

	if metadata == nil {
		return time.Time{}
	}

	return metadata.BootstrapTime
}

func SetPID(pid int) status.Status {
	bootstrapFileMu.Lock()
	defer bootstrapFileMu.Unlock()

	if metadata == nil {
		return status.FailedPreconditionErrorf("bootstrap metadata is not initialized")
	}

	loaded := *metadata
	loaded.PID = pid

	if st := saveMetadata(bootStrapFile, &loaded); !st.OK() {
		return st
	}

	metadata = &loaded
	return status.OkStatus()
}

func SetupBootstrap() status.Status {
	bootstrapFileMu.Lock()
	defer bootstrapFileMu.Unlock()

	if metadata == nil {
		return status.FailedPreconditionErrorf("bootstrap metadata is not initialized")
	}

	if !metadata.BootstrapTime.IsZero() {
		return status.OkStatus()
	}

	loaded := *metadata
	loaded.BootstrapTime = time.Now()

	if st := saveMetadata(bootStrapFile, &loaded); !st.OK() {
		return st
	}

	metadata = &loaded
	return status.OkStatus()
}

func saveMetadata(path string, data *Metadata) status.Status {
	if path == "" {
		return status.FailedPreconditionErrorf("bootstrap file path is not initialized")
	}

	content, err := yaml.Marshal(data)
	if err != nil {
		return status.InternalErrorf("marshal bootstrap metadata: %v", err)
	}

	if err := os.WriteFile(path, content, 0600); err != nil {
		return status.InternalErrorf("write bootstrap file %q: %v", path, err)
	}

	return status.OkStatus()
}

// Bootstrap performs the initial bootstrap operation.
func Bootstrap(path string) status.Status {
	return bootstrap(path, "")
}

// BootstrapWithKey performs the initial bootstrap operation with a custom API key.
func BootstrapWithKey(path, key string) status.Status {
	if st := CheckKeyValid(key); !st.OK() {
		return st
	}

	return bootstrap(path, key)
}

func bootstrap(path, key string) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf("bootstrap file path is empty")
	}

	bootstrapFileMu.Lock()
	defer bootstrapFileMu.Unlock()

	var loaded Metadata

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return status.InternalErrorf("read bootstrap file %q: %v", path, err)
		}

		loaded = Metadata{
			APIKey:        key,
			PID:           -1,
			BootstrapTime: time.Time{},
		}

		if loaded.APIKey == "" {
			loaded.APIKey = generateApikey()
		}
	} else {
		if err := yaml.Unmarshal(data, &loaded); err != nil {
			return status.InternalErrorf("unmarshal bootstrap file %q: %v", path, err)
		}

		if key != "" {
			loaded.APIKey = key
		}

		loaded.PID = -1
	}

	data, err = yaml.Marshal(&loaded)
	if err != nil {
		return status.InternalErrorf("marshal bootstrap metadata: %v", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return status.InternalErrorf("write bootstrap file %q: %v", path, err)
	}

	bootStrapFile = path
	metadata = &loaded

	return status.OkStatus()
}

func generateApikey() string {
	id := uuid.NewString()
	id = strings.ReplaceAll(id, "-", "")

	return fmt.Sprintf(
		"km-%s-%s-%s-%s",
		id[0:4],
		id[4:8],
		id[8:12],
		id[12:16],
	)
}

// CheckKeyValid checks whether the API key has a valid format.
func CheckKeyValid(key string) status.Status {
	if !strings.HasPrefix(key, "km-") {
		return status.InvalidArgumentErrorf("invalid API key prefix")
	}

	value := key[len("km-"):]
	if len(value) < 6 {
		return status.InvalidArgumentErrorf("API key must contain at least 6 characters after the prefix")
	}

	for _, c := range value {
		if !((c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '-') {
			return status.InvalidArgumentErrorf("API key contains invalid characters")
		}
	}

	return status.OkStatus()
}
