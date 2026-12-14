// Package notify manda notificações do desktop pelo D-Bus
// (org.freedesktop.Notifications), sem CGo.
package notify

import "github.com/godbus/dbus/v5"

// Send mostra uma notificação. Sem barramento de sessão (SSH, CI) devolve
// erro, que quem chama pode ignorar.
func Send(title, body string) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	return obj.Call("org.freedesktop.Notifications.Notify", 0,
		"Glazeminal", uint32(0), "glazeminal", title, body,
		[]string{}, map[string]dbus.Variant{}, int32(-1)).Err
}
