// Package ui embute o front compilado (ui/dist) no binário.
package ui

import "embed"

//go:embed all:dist
var Dist embed.FS
