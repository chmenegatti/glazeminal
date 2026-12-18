//go:build !linux

package navguard

import "unsafe"

// Install não faz nada fora do Linux (ainda).
func Install(window unsafe.Pointer, r Rule, log func(string, ...any)) error { return nil }
