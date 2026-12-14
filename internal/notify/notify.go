// Package notify manda notificações do desktop pelo D-Bus
// (org.freedesktop.Notifications), sem CGo.
package notify

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/godbus/dbus/v5"
)

// sessionAddress acha o barramento de sessão sem dbus-launch (que o godbus
// tenta por conta própria e deixaria um daemon solto, além de mudar o
// ambiente do processo e dos painéis seguintes).
func sessionAddress() (string, error) {
	if a := os.Getenv("DBUS_SESSION_BUS_ADDRESS"); a != "" {
		return a, nil
	}
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		return "", errors.New("sem barramento D-Bus de sessão")
	}
	bus := filepath.Join(dir, "bus")
	if _, err := os.Stat(bus); err != nil {
		return "", errors.New("sem barramento D-Bus de sessão")
	}
	return "unix:path=" + bus, nil
}

// Send mostra uma notificação. Sem barramento de sessão (SSH, CI) devolve
// erro, que quem chama pode ignorar.
func Send(title, body string) error {
	addr, err := sessionAddress()
	if err != nil {
		return err
	}
	conn, err := dbus.Connect(addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	return obj.Call("org.freedesktop.Notifications.Notify", 0,
		"Glazeminal", uint32(0), "glazeminal", title, body,
		[]string{}, map[string]dbus.Variant{}, int32(-1)).Err
}
