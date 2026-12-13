package config

import (
	"strings"
	"testing"
)

func envFrom(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadEnv(t *testing.T) {
	_, err := LoadEnv(envFrom(nil), false)
	if err == nil || !strings.Contains(err.Error(), "BUNBOARD_TOKEN") {
		t.Errorf("missing token error = %v", err)
	}

	env, err := LoadEnv(envFrom(nil), true)
	if err != nil {
		t.Fatalf("dry run without token: %v", err)
	}
	if env.ConfigPath != "/etc/bunboard/config.toml" {
		t.Errorf("default ConfigPath = %q", env.ConfigPath)
	}

	env, err = LoadEnv(envFrom(map[string]string{
		"BUNBOARD_TOKEN":  "tok",
		"BUNBOARD_CONFIG": "/tmp/x.toml",
	}), false)
	if err != nil {
		t.Fatalf("LoadEnv: %v", err)
	}
	if env.Token != "tok" || env.ConfigPath != "/tmp/x.toml" {
		t.Errorf("env = %+v", env)
	}
}
