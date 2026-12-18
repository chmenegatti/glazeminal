//go:build !linux

package navguard

import (
	"errors"
	"unsafe"
)

// Install ainda não existe fora do Linux: o erro desliga os painéis.
func Install(window unsafe.Pointer, r Rule, log func(string, ...any)) error {
	return errors.New("guarda de navegação só existe no Linux")
}
