//go:build !unix

package plugins

// lockFile sem trava entre processos fora do Unix (só a trava do processo).
func lockFile(string) (func(), error) { return func() {}, nil }
