package httpapi

import (
	"net/http"
	"net/netip"
	"os"
)

// Only the configured TCP peer may supply the single address overwritten by Caddy.
// Invalid or ambiguous headers share the peer limit. Never use a forwarded chain.
func rateIP(r *http.Request) string {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || peer.Addr().Zone() != "" {
		return "unknown"
	}
	ip := peer.Addr().Unmap()
	trusted, err := netip.ParseAddr(os.Getenv("TORGA_TRUSTED_PROXY_IP"))
	if err == nil && trusted.Zone() == "" && trusted.Unmap() == ip {
		values := r.Header.Values("X-Torga-Client-IP")
		if len(values) == 1 {
			if client, err := netip.ParseAddr(values[0]); err == nil && client.Zone() == "" && !client.Unmap().IsUnspecified() && !client.Unmap().IsMulticast() {
				return client.Unmap().String()
			}
		}
	}
	return ip.String()
}
