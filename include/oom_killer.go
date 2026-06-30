package include

import (
	"github.com/pulsarvpn/sing-box/adapter/service"
	"github.com/pulsarvpn/sing-box/service/oomkiller"
)

func registerOOMKillerService(registry *service.Registry) {
	oomkiller.RegisterService(registry)
}
