package config

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

//go:embed testdata/server.yaml
var serverConfigTemplate []byte

const expectedAppKey = "your-kumo-api-key"

func writeConfig(t *testing.T, content []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "server.yaml")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write configuration: %v", err)
	}
	return path
}

func loadTemplate(t *testing.T) Server {
	t.Helper()

	path := writeConfig(t, serverConfigTemplate)

	var conf Server
	if _, st := Load(path, &conf); !st.OK() {
		t.Fatalf("load configuration template: %s", st.Message())
	}
	return conf
}

func marshalConfig(t *testing.T, conf *Server) []byte {
	t.Helper()

	data, err := yaml.Marshal(conf)
	if err != nil {
		t.Fatalf("marshal configuration: %v", err)
	}
	return data
}

func TestLoad(t *testing.T) {
	t.Run("load complete template", func(t *testing.T) {
		conf := loadTemplate(t)

		if reflect.DeepEqual(conf, Server{}) {
			t.Fatal("loaded configuration is empty")
		}

		if conf.AppKey != expectedAppKey {
			t.Fatalf("unexpected app-key: got %q, want %q", conf.AppKey, expectedAppKey)
		}
	})

	t.Run("empty path", func(t *testing.T) {
		var conf Server

		if _, st := Load("", &conf); st.OK() {
			t.Fatal("expected error for empty path")
		}
	})

	t.Run("nil destination", func(t *testing.T) {
		if _, st := Load("server.yaml", nil); st.OK() {
			t.Fatal("expected error for nil destination")
		}
	})

	t.Run("file not found", func(t *testing.T) {
		var conf Server

		_, st := Load(filepath.Join(t.TempDir(), "missing.yaml"), &conf)
		if st.OK() {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("invalid YAML does not modify destination", func(t *testing.T) {
		path := writeConfig(t, []byte("app: [invalid"))

		before := loadTemplate(t)
		conf := before

		if _, st := Load(path, &conf); st.OK() {
			t.Fatal("expected error for invalid YAML")
		}

		if !reflect.DeepEqual(conf, before) {
			t.Fatal("destination was modified after failed load")
		}
	})
}

func TestLoadFiles(t *testing.T) {
	t.Run("load first successful file", func(t *testing.T) {
		first := writeConfig(t, serverConfigTemplate)
		second := writeConfig(t, []byte("app:\n  node: second\n"))

		var conf Server
		if _, st := LoadFiles([]string{first, second}, &conf); !st.OK() {
			t.Fatalf("load files: %s", st.Message())
		}

		expected := loadTemplate(t)
		if !bytes.Equal(marshalConfig(t, &conf), marshalConfig(t, &expected)) {
			t.Fatal("LoadFiles did not load the first successful file")
		}
	})

	t.Run("skip missing file", func(t *testing.T) {
		valid := writeConfig(t, serverConfigTemplate)
		missing := filepath.Join(t.TempDir(), "missing.yaml")

		var conf Server
		if _, st := LoadFiles([]string{missing, valid}, &conf); !st.OK() {
			t.Fatalf("load files: %s", st.Message())
		}

		expected := loadTemplate(t)
		if !bytes.Equal(marshalConfig(t, &conf), marshalConfig(t, &expected)) {
			t.Fatal("unexpected configuration loaded")
		}
	})

	t.Run("empty paths", func(t *testing.T) {
		var conf Server

		if _, st := LoadFiles(nil, &conf); st.OK() {
			t.Fatal("expected error for empty paths")
		}
	})

	t.Run("nil destination", func(t *testing.T) {
		path := writeConfig(t, serverConfigTemplate)

		if _, st := LoadFiles([]string{path}, nil); st.OK() {
			t.Fatal("expected error for nil destination")
		}
	})

	t.Run("all files fail", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.yaml")

		before := loadTemplate(t)
		conf := before

		if _, st := LoadFiles([]string{missing}, &conf); st.OK() {
			t.Fatal("expected error when all files fail")
		}

		if !reflect.DeepEqual(conf, before) {
			t.Fatal("destination was modified after failed load")
		}
	})
}

func TestReload(t *testing.T) {
	t.Run("reload configuration", func(t *testing.T) {
		path := writeConfig(t, []byte("app:\n  node: before\n"))

		var conf Server
		v, st := Load(path, &conf)
		if !st.OK() {
			t.Fatalf("load configuration: %s", st.Message())
		}

		if got := v.GetString("app.node"); got != "before" {
			t.Fatalf("unexpected initial value: got %q, want %q", got, "before")
		}

		if err := os.WriteFile(path, []byte("app:\n  node: after\n"), 0644); err != nil {
			t.Fatalf("update configuration file: %v", err)
		}

		if st := Reload(v); !st.OK() {
			t.Fatalf("reload configuration: %s", st.Message())
		}

		if got := v.GetString("app.node"); got != "after" {
			t.Fatalf("unexpected reloaded value: got %q, want %q", got, "after")
		}

		// Reload only refreshes Viper; it does not update the Server value.
		if conf.AppKey != "" {
			t.Fatalf("unexpected Server update after reload: %q", conf.AppKey)
		}
	})

	t.Run("nil Viper", func(t *testing.T) {
		if st := Reload(nil); st.OK() {
			t.Fatal("expected error for nil Viper")
		}
	})

	t.Run("configuration file unavailable", func(t *testing.T) {
		path := writeConfig(t, []byte("app:\n  node: before\n"))

		var conf Server
		v, st := Load(path, &conf)
		if !st.OK() {
			t.Fatalf("load configuration: %s", st.Message())
		}

		if err := os.Remove(path); err != nil {
			t.Fatalf("remove configuration file: %v", err)
		}

		if st := Reload(v); st.OK() {
			t.Fatal("expected error when configuration file is unavailable")
		}
	})
}

func TestSerialize(t *testing.T) {
	t.Run("complete template round trip", func(t *testing.T) {
		original := loadTemplate(t)

		if original.AppKey != expectedAppKey {
			t.Fatalf("unexpected original app-key: got %q, want %q", original.AppKey, expectedAppKey)
		}

		outputPath := filepath.Join(t.TempDir(), "serialized.yaml")
		if st := Serialize(outputPath, &original); !st.OK() {
			t.Fatalf("serialize configuration: %s", st.Message())
		}

		data, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatalf("read serialized configuration: %v", err)
		}
		if len(data) == 0 {
			t.Fatal("serialized configuration is empty")
		}

		var loaded Server
		if _, st := Load(outputPath, &loaded); !st.OK() {
			t.Fatalf("load serialized configuration: %s", st.Message())
		}

		if loaded.AppKey != expectedAppKey {
			t.Fatalf("unexpected serialized app-key: got %q, want %q", loaded.AppKey, expectedAppKey)
		}

		want := marshalConfig(t, &original)
		got := marshalConfig(t, &loaded)

		if !bytes.Equal(got, want) {
			t.Fatalf(
				"configuration round-trip mismatch:\n--- want ---\n%s\n--- got ---\n%s",
				want,
				got,
			)
		}
	})

	t.Run("empty path", func(t *testing.T) {
		conf := loadTemplate(t)

		if st := Serialize("", &conf); st.OK() {
			t.Fatal("expected error for empty path")
		}
	})

	t.Run("nil source", func(t *testing.T) {
		if st := Serialize(filepath.Join(t.TempDir(), "server.yaml"), nil); st.OK() {
			t.Fatal("expected error for nil source")
		}
	})

	t.Run("write failure", func(t *testing.T) {
		conf := loadTemplate(t)

		if st := Serialize(t.TempDir(), &conf); st.OK() {
			t.Fatal("expected error when output path is a directory")
		}
	})
}
