package radio

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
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
		if blocked(ip) {
			return fmt.Errorf("endereço recusado: %s", ip)
		}
		return nil
	}
	return d
}

func blocked(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast()
}

// CheckURL confere o endereço de uma rádio que a página busca direto (HLS):
// só http/https, e o nome não pode apontar para a rede da casa. Não cobre
// DNS que muda depois da conferência; o repasse (os outros formatos) cobre.
func CheckURL(ctx context.Context, raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("esquema recusado: %s", u.Scheme)
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname())
	if err != nil {
		return err
	}
	for _, ip := range ips {
		if blocked(ip) {
			return fmt.Errorf("endereço recusado: %s", ip)
		}
	}
	return nil
}
