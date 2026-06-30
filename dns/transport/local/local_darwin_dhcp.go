//go:build darwin && with_dhcp

package local

import (
	"context"

	"github.com/pulsarvpn/sing-box/dns"
	"github.com/pulsarvpn/sing-box/dns/transport/dhcp"
	"github.com/pulsarvpn/sing-box/log"
	N "github.com/sagernet/sing/common/network"
)

func newDHCPTransport(transportAdapter dns.TransportAdapter, ctx context.Context, dialer N.Dialer, logger log.ContextLogger) dhcpTransport {
	return dhcp.NewRawTransport(transportAdapter, ctx, dialer, logger)
}
