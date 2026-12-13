package config

import "fmt"

const defaultConfigPath = "/etc/bunboard/config.toml"

// Env holds settings that come from the environment rather than the config
// file. The token lives here so the config file can be shared safely.
type Env struct {
	Token      string
	ConfigPath string
}

// LoadEnv reads BUNBOARD_TOKEN and BUNBOARD_CONFIG. The token is optional in
// dry-run mode, since nothing is sent to the board.
func LoadEnv(getenv func(string) string, dryRun bool) (Env, error) {
	env := Env{
		Token:      getenv("BUNBOARD_TOKEN"),
		ConfigPath: getenv("BUNBOARD_CONFIG"),
	}
	if env.ConfigPath == "" {
		env.ConfigPath = defaultConfigPath
	}
	if env.Token == "" && !dryRun {
		return Env{}, fmt.Errorf("BUNBOARD_TOKEN is not set (create a Vestaboard Cloud API token with Read and Write access)")
	}
	return env, nil
}
