package config

import (
	"bytes"
	_ "embed"
	"testing"

	"gopkg.in/yaml.v3"
)

//go:embed testdata/server.yaml
var serverConfigSchema []byte

func TestServerConfigMatchesSchema(t *testing.T) {
	decoder := yaml.NewDecoder(bytes.NewReader(serverConfigSchema))
	decoder.KnownFields(true)

	var cfg Server
	if err := decoder.Decode(&cfg); err != nil {
		t.Fatalf("configuration template does not match config.Server: %v", err)
	}
}
