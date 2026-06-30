//go:build with_amneziawg

package include

import (
	"github.com/pulsarvpn/sing-box/adapter/endpoint"
	"github.com/pulsarvpn/sing-box/protocol/amneziawg"
)

func registerAmneziaWGEndpoint(registry *endpoint.Registry) {
	amneziawg.RegisterEndpoint(registry)
}
