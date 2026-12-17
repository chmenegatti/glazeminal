package radio

import (
	"fmt"
	"net"
	"net/netip"
	"syscall"
	"time"
)

// guardedDialer recusa, já com o endereço resolvido (vale para DNS e
// redirecionamentos), loopback, rede privada, link-local e endereço não
// especificado: uma rádio do catálogo não alcança a rede da casa.
func guardedDialer(allowPrivate bool) *net.Dialer {
	d := &net.Dialer{Timeout: 10 * time.Second}
	if allowPrivate {
		return d
	}
	d.Control = func(network, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		ip, err := netip.ParseAddr(host)
		if err != nil {
			return err
		}
		ip = ip.Unmap()
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
			ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
			return fmt.Errorf("endereço recusado: %s", ip)
		}
		return nil
	}
	return d
}
