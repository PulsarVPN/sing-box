package option

import (
	"net/netip"

	"github.com/sagernet/sing/common/json/badoption"
)

// AmneziaWGAdvancedOptions provides AmneziaWG obfuscation parameters on top of
// standard WireGuard, as accepted by amnezia-vpn/amneziawg-go v0.2.19
// (AmneziaWG 2.0). Field-to-UAPI mapping is noted per line.
//
// AmneziaWG 2.0 adds: s3/s4 padding, range-capable string magic headers
// (h1-h4, "N" or "min-max"), and CPS signature packets (i1-i5). The server
// (worker ObfuscationConfig → core → ConnectResponse) emits these by default.
type AmneziaWGAdvancedOptions struct {
	JunkPacketCount         int `json:"junk_packet_count,omitempty"`          // jc
	JunkPacketMinSize       int `json:"junk_packet_min_size,omitempty"`       // jmin
	JunkPacketMaxSize       int `json:"junk_packet_max_size,omitempty"`       // jmax
	InitPacketJunkSize      int `json:"init_packet_junk_size,omitempty"`      // s1
	ResponsePacketJunkSize  int `json:"response_packet_junk_size,omitempty"`  // s2
	CookiePacketJunkSize    int `json:"cookie_packet_junk_size,omitempty"`    // s3
	TransportPacketJunkSize int `json:"transport_packet_junk_size,omitempty"` // s4
	// AmneziaWG 2.0 magic headers are range-capable strings ("N" or "min-max"),
	// parsed by amneziawg-go's newMagicHeader. Sent as JSON strings.
	InitPacketMagicHeader      string `json:"init_packet_magic_header,omitempty"`      // h1
	ResponsePacketMagicHeader  string `json:"response_packet_magic_header,omitempty"`  // h2
	UnderloadPacketMagicHeader string `json:"underload_packet_magic_header,omitempty"` // h3
	TransportPacketMagicHeader string `json:"transport_packet_magic_header,omitempty"` // h4
	// AmneziaWG 2.0 CPS signature / special packets (i1-i5). Each is an
	// obfuscation-chain template string parsed by amneziawg-go's newObfChain;
	// passed through to UAPI verbatim. Empty = unset.
	SpecialPacket1 string `json:"i1,omitempty"` // i1
	SpecialPacket2 string `json:"i2,omitempty"` // i2
	SpecialPacket3 string `json:"i3,omitempty"` // i3
	SpecialPacket4 string `json:"i4,omitempty"` // i4
	SpecialPacket5 string `json:"i5,omitempty"` // i5
}

type AmneziaWGEndpointOptions struct {
	System     bool                             `json:"system,omitempty"`
	Name       string                           `json:"name,omitempty"`
	MTU        uint32                           `json:"mtu,omitempty"`
	Address    badoption.Listable[netip.Prefix] `json:"address"`
	PrivateKey string                           `json:"private_key"`
	ListenPort uint16                           `json:"listen_port,omitempty"`
	Peers      []AmneziaWGPeer                  `json:"peers,omitempty"`
	UDPTimeout badoption.Duration               `json:"udp_timeout,omitempty"`
	Workers    int                              `json:"workers,omitempty"`
	AmneziaWGAdvancedOptions
	DialerOptions
}

type AmneziaWGPeer struct {
	Address                     string                           `json:"address,omitempty"`
	Port                        uint16                           `json:"port,omitempty"`
	PublicKey                   string                           `json:"public_key,omitempty"`
	PreSharedKey                string                           `json:"pre_shared_key,omitempty"`
	AllowedIPs                  badoption.Listable[netip.Prefix] `json:"allowed_ips,omitempty"`
	PersistentKeepaliveInterval uint16                           `json:"persistent_keepalive_interval,omitempty"`
	Reserved                    []uint8                          `json:"reserved,omitempty"`
}
