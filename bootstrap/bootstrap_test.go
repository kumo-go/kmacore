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
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func resetBootstrapState(t *testing.T) {
	t.Helper()

	bootstrapFileMu.Lock()
	bootStrapFile = ""
	metadata = nil
	bootstrapFileMu.Unlock()

	t.Cleanup(func() {
		bootstrapFileMu.Lock()
		bootStrapFile = ""
		metadata = nil
		bootstrapFileMu.Unlock()
	})
}

func readMetadataFile(t *testing.T, path string) Metadata {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read metadata file: %v", err)
	}

	var result Metadata
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Fatalf("unmarshal metadata file: %v", err)
	}

	return result
}

func writeMetadataFile(t *testing.T, path string, value Metadata) {
	t.Helper()

	data, err := yaml.Marshal(&value)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write metadata file: %v", err)
	}
}

func TestCheckKeyValid(t *testing.T) {
	tests := []struct {
		name string
		key  string
		ok   bool
	}{
		{name: "official format", key: "km-a1b2-c3d4-e5f6-7890", ok: true},
		{name: "custom format", key: "km-customkey123", ok: true},
		{name: "minimum length", key: "km-abcdef", ok: true},
		{name: "too short", key: "km-abcde", ok: false},
		{name: "empty", key: "", ok: false},
		{name: "missing prefix", key: "abcdef123", ok: false},
		{name: "invalid prefix", key: "api-abcdef", ok: false},
		{name: "invalid character", key: "km-abc_def", ok: false},
		{name: "non ASCII", key: "km-abcdef中", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := CheckKeyValid(tt.key)
			if st.OK() != tt.ok {
				t.Fatalf("CheckKeyValid(%q).OK() = %v, want %v; status: %v",
					tt.key, st.OK(), tt.ok, st)
			}
		})
	}
}

func TestBootstrapCreatesMetadata(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")

	st := Bootstrap(path)
	if !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	if GetAPIKey() == "" {
		t.Fatal("API key should not be empty")
	}
	if GetPID() != -1 {
		t.Fatalf("PID = %d, want -1", GetPID())
	}
	if HasBootstrap() {
		t.Fatal("HasBootstrap() = true, want false")
	}
	if !GetBootstrapTime().IsZero() {
		t.Fatalf("BootstrapTime = %v, want zero value", GetBootstrapTime())
	}
	if GetBootstrapFile() != path {
		t.Fatalf("BootstrapFile = %q, want %q", GetBootstrapFile(), path)
	}

	persisted := readMetadataFile(t, path)
	if persisted.APIKey != GetAPIKey() {
		t.Fatalf("persisted APIKey = %q, want %q", persisted.APIKey, GetAPIKey())
	}
	if persisted.PID != -1 {
		t.Fatalf("persisted PID = %d, want -1", persisted.PID)
	}
	if !persisted.BootstrapTime.IsZero() {
		t.Fatalf("persisted BootstrapTime = %v, want zero value", persisted.BootstrapTime)
	}
}

func TestBootstrapLoadsExistingMetadata(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	bootstrapTime := time.Date(2026, 12, 8, 10, 30, 0, 0, time.UTC)

	expected := Metadata{
		APIKey:        "km-existing-key-123",
		PID:           12345,
		BootstrapTime: bootstrapTime,
	}
	writeMetadataFile(t, path, expected)

	st := Bootstrap(path)
	if !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	if GetAPIKey() != expected.APIKey {
		t.Fatalf("APIKey = %q, want %q", GetAPIKey(), expected.APIKey)
	}
	if GetPID() != -1 {
		t.Fatalf("PID = %d, want -1", GetPID())
	}
	if !GetBootstrapTime().Equal(bootstrapTime) {
		t.Fatalf("BootstrapTime = %v, want %v", GetBootstrapTime(), bootstrapTime)
	}
	if !HasBootstrap() {
		t.Fatal("HasBootstrap() = false, want true")
	}

	persisted := readMetadataFile(t, path)
	if persisted.APIKey != expected.APIKey {
		t.Fatalf("persisted APIKey = %q, want %q", persisted.APIKey, expected.APIKey)
	}
	if persisted.PID != -1 {
		t.Fatalf("persisted PID = %d, want -1", persisted.PID)
	}
	if !persisted.BootstrapTime.Equal(bootstrapTime) {
		t.Fatalf("persisted BootstrapTime = %v, want %v",
			persisted.BootstrapTime, bootstrapTime)
	}
}

func TestBootstrapRejectsInvalidYAML(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	content := []byte("api-key: [invalid")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("write invalid YAML: %v", err)
	}

	st := Bootstrap(path)
	if st.OK() {
		t.Fatal("Bootstrap() succeeded with invalid YAML, want error")
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read bootstrap file: %v", err)
	}
	if string(got) != string(content) {
		t.Fatal("invalid YAML file should not be overwritten")
	}
}

func TestBootstrapWithKeyCreatesMetadata(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	key := "km-custom-api-key-123"

	st := BootstrapWithKey(path, key)
	if !st.OK() {
		t.Fatalf("BootstrapWithKey() failed: %v", st)
	}

	if GetAPIKey() != key {
		t.Fatalf("APIKey = %q, want %q", GetAPIKey(), key)
	}
	if GetPID() != -1 {
		t.Fatalf("PID = %d, want -1", GetPID())
	}

	persisted := readMetadataFile(t, path)
	if persisted.APIKey != key {
		t.Fatalf("persisted APIKey = %q, want %q", persisted.APIKey, key)
	}
}

func TestBootstrapWithKeyOverridesExistingKey(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	bootstrapTime := time.Date(2026, 12, 8, 10, 30, 0, 0, time.UTC)

	writeMetadataFile(t, path, Metadata{
		APIKey:        "km-old-key-123",
		PID:           12345,
		BootstrapTime: bootstrapTime,
	})

	newKey := "km-new-custom-key"
	st := BootstrapWithKey(path, newKey)
	if !st.OK() {
		t.Fatalf("BootstrapWithKey() failed: %v", st)
	}

	if GetAPIKey() != newKey {
		t.Fatalf("APIKey = %q, want %q", GetAPIKey(), newKey)
	}
	if GetPID() != -1 {
		t.Fatalf("PID = %d, want -1", GetPID())
	}
	if !GetBootstrapTime().Equal(bootstrapTime) {
		t.Fatalf("BootstrapTime = %v, want %v", GetBootstrapTime(), bootstrapTime)
	}
}

func TestBootstrapWithKeyRejectsInvalidKey(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")

	st := BootstrapWithKey(path, "invalid-key")
	if st.OK() {
		t.Fatal("BootstrapWithKey() succeeded with invalid key, want error")
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("bootstrap file should not be created, stat error: %v", err)
	}
}

func TestBootstrapRejectsEmptyPath(t *testing.T) {
	resetBootstrapState(t)

	st := Bootstrap("")
	if st.OK() {
		t.Fatal("Bootstrap() succeeded with empty path, want error")
	}
}

func TestGettersBeforeBootstrap(t *testing.T) {
	resetBootstrapState(t)

	if HasBootstrap() {
		t.Fatal("HasBootstrap() = true, want false")
	}
	if GetAPIKey() != "" {
		t.Fatalf("APIKey = %q, want empty", GetAPIKey())
	}
	if GetPID() != -1 {
		t.Fatalf("PID = %d, want -1", GetPID())
	}
	if !GetBootstrapTime().IsZero() {
		t.Fatalf("BootstrapTime = %v, want zero value", GetBootstrapTime())
	}
}

func TestSetPID(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	if st := Bootstrap(path); !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	const pid = 12345
	st := SetPID(pid)
	if !st.OK() {
		t.Fatalf("SetPID() failed: %v", st)
	}

	if GetPID() != pid {
		t.Fatalf("PID = %d, want %d", GetPID(), pid)
	}

	persisted := readMetadataFile(t, path)
	if persisted.PID != pid {
		t.Fatalf("persisted PID = %d, want %d", persisted.PID, pid)
	}
}

func TestSetPIDBeforeBootstrap(t *testing.T) {
	resetBootstrapState(t)

	st := SetPID(12345)
	if st.OK() {
		t.Fatal("SetPID() succeeded before Bootstrap(), want error")
	}
}

func TestSetupBootstrap(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	if st := Bootstrap(path); !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	if HasBootstrap() {
		t.Fatal("bootstrap should not be completed initially")
	}

	st := SetupBootstrap()
	if !st.OK() {
		t.Fatalf("SetupBootstrap() failed: %v", st)
	}

	firstTime := GetBootstrapTime()
	if firstTime.IsZero() {
		t.Fatal("BootstrapTime should be set")
	}
	if !HasBootstrap() {
		t.Fatal("HasBootstrap() = false after SetupBootstrap(), want true")
	}

	persisted := readMetadataFile(t, path)
	if !persisted.BootstrapTime.Equal(firstTime) {
		t.Fatalf("persisted BootstrapTime = %v, want %v",
			persisted.BootstrapTime, firstTime)
	}

	time.Sleep(10 * time.Millisecond)

	st = SetupBootstrap()
	if !st.OK() {
		t.Fatalf("second SetupBootstrap() failed: %v", st)
	}

	if !GetBootstrapTime().Equal(firstTime) {
		t.Fatalf("BootstrapTime changed on repeated SetupBootstrap(): got %v, want %v",
			GetBootstrapTime(), firstTime)
	}
}

func TestSetupBootstrapBeforeBootstrap(t *testing.T) {
	resetBootstrapState(t)

	st := SetupBootstrap()
	if st.OK() {
		t.Fatal("SetupBootstrap() succeeded before Bootstrap(), want error")
	}
}

func TestSetupBootstrapConcurrent(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	if st := Bootstrap(path); !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	const workers = 16

	var wg sync.WaitGroup
	errs := make(chan string, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			if st := SetupBootstrap(); !st.OK() {
				errs <- st.Error()
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("SetupBootstrap() failed: %s", err)
	}

	if !HasBootstrap() {
		t.Fatal("bootstrap should be completed")
	}

	persisted := readMetadataFile(t, path)
	if !persisted.BootstrapTime.Equal(GetBootstrapTime()) {
		t.Fatalf("persisted BootstrapTime = %v, in-memory BootstrapTime = %v",
			persisted.BootstrapTime, GetBootstrapTime())
	}
}

func TestSetPIDPersistenceFailure(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	if st := Bootstrap(path); !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	oldPID := GetPID()

	// Make the metadata path unwritable by replacing it with a directory.
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove bootstrap file: %v", err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatalf("create directory: %v", err)
	}

	st := SetPID(12345)
	if st.OK() {
		t.Fatal("SetPID() succeeded with invalid metadata path, want error")
	}

	if GetPID() != oldPID {
		t.Fatalf("PID changed after persistence failure: got %d, want %d",
			GetPID(), oldPID)
	}
}

func TestSetupBootstrapPersistenceFailure(t *testing.T) {
	resetBootstrapState(t)

	path := filepath.Join(t.TempDir(), "bootstrap.yaml")
	if st := Bootstrap(path); !st.OK() {
		t.Fatalf("Bootstrap() failed: %v", st)
	}

	if err := os.Remove(path); err != nil {
		t.Fatalf("remove bootstrap file: %v", err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatalf("create directory: %v", err)
	}

	st := SetupBootstrap()
	if st.OK() {
		t.Fatal("SetupBootstrap() succeeded with invalid metadata path, want error")
	}

	if HasBootstrap() {
		t.Fatal("bootstrap state should remain incomplete after persistence failure")
	}
}

func TestGeneratedAPIKeyFormat(t *testing.T) {
	key := generateApikey()

	if !strings.HasPrefix(key, "km-") {
		t.Fatalf("generated API key %q does not have km- prefix", key)
	}

	st := CheckKeyValid(key)
	if !st.OK() {
		t.Fatalf("generated API key %q is invalid: %v", key, st)
	}
}
