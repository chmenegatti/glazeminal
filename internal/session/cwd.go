package session

import (
	"os"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/chmenegatti/glazeminal/internal/screen"
)

var localHost, _ = os.Hostname()

// noteCwd guarda o OSC 7 se ele for desta máquina (num ssh o caminho é do
// host remoto e não serve para abrir painel aqui).
func (s *Session) noteCwd(ev screen.EvCwd) {
	if ev.Path == "" || (ev.Host != "" && ev.Host != localHost && ev.Host != "localhost") {
		return
	}
	p := ev.Path
	s.osc7.Store(&p)
	if s.o.OnCwd != nil {
		s.o.OnCwd(p)
	}
}

// Cwd é o diretório para abrir um painel "no mesmo lugar": o último OSC 7
// local; senão o cwd do processo em primeiro plano no PTY; senão Options.Dir.
func (s *Session) Cwd() string {
	if p := s.osc7.Load(); p != nil {
		return *p
	}
	if d, ok := s.foregroundCwd(); ok {
		return d
	}
	return s.o.Dir
}

func (s *Session) foregroundCwd() (string, bool) {
	var pgrp int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, s.ptmx.Fd(), syscall.TIOCGPGRP,
		uintptr(unsafe.Pointer(&pgrp))); errno != 0 || pgrp <= 0 {
		return "", false
	}
	d, err := os.Readlink("/proc/" + strconv.Itoa(int(pgrp)) + "/cwd")
	return d, err == nil
}
