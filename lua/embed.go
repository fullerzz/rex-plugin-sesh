// Package lua holds the Rex config module. Baxter loads it from a checkout,
// and `rex-sesh lua` prints it with a setup call.
package lua

import _ "embed"

// Module is lua/rex-sesh/init.lua: a Lua chunk that returns a table with a
// setup function.
//
//go:embed rex-sesh/init.lua
var Module string
