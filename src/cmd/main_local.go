//go:build run_as_local

package main

import "os"

// Local builds (go build -tags run_as_local) load their environmental config
// from ./config/local instead of ./config, which is used by Docker/release
// builds. Must run before config.LoadConfig; an init() guarantees that.
// An explicitly set CTOOLENVIRONMENTCONFIG still takes precedence.
func init() {
	if _, set := os.LookupEnv("CTOOLENVIRONMENTCONFIG"); !set {
		_ = os.Setenv("CTOOLENVIRONMENTCONFIG", "./config/local")
	}
}
