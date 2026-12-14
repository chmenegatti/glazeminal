package notify

import "testing"

func TestNotifyWithoutBusFails(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nao/existe")
	if err := Send("a", "b"); err == nil {
		t.Fatal("esperava erro")
	}
}
