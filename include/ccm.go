//go:build with_ccm && (!darwin || cgo)

package include

import (
	"github.com/pulsarvpn/sing-box/adapter/service"
	"github.com/pulsarvpn/sing-box/service/ccm"
)

func registerCCMService(registry *service.Registry) {
	ccm.RegisterService(registry)
}
