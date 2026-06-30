package option

import (
	"testing"

	"github.com/sagernet/sing/common/json"
)

// Validates that AmneziaWGEndpointOptions unmarshals the exact JSON shape the
// android client emits (app/.../singbox/ConfigGenerator.kt), so the client <->
// sing-box config contract for AmneziaWG 2.0 cannot silently drift.
func TestAmneziaWGEndpointOptionsSchema(t *testing.T) {
	const cfg = `{
		"system": false,
		"name": "wg0",
		"mtu": 1280,
		"address": ["10.0.0.2/32"],
		"private_key": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"junk_packet_count": 4,
		"junk_packet_min_size": 40,
		"junk_packet_max_size": 70,
		"init_packet_junk_size": 0,
		"response_packet_junk_size": 0,
		"cookie_packet_junk_size": 0,
		"transport_packet_junk_size": 0,
		"init_packet_magic_header": "1020325451",
		"response_packet_magic_header": "2461387051",
		"underload_packet_magic_header": "3623208306",
		"transport_packet_magic_header": "1000-2000",
		"i1": "<b 0xf1 0xff><t 0x1a2b>",
		"i5": "<r 64>",
		"peers": [
			{
				"address": "192.0.2.1",
				"port": 51820,
				"public_key": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
				"allowed_ips": ["0.0.0.0/0", "::/0"],
				"persistent_keepalive_interval": 25
			}
		]
	}`
	var opts AmneziaWGEndpointOptions
	if err := json.Unmarshal([]byte(cfg), &opts); err != nil {
		t.Fatalf("unmarshal AmneziaWGEndpointOptions: %v", err)
	}
	if opts.JunkPacketCount != 4 || opts.JunkPacketMinSize != 40 || opts.JunkPacketMaxSize != 70 {
		t.Fatalf("junk params mismatch: %+v", opts.AmneziaWGAdvancedOptions)
	}
	if opts.InitPacketMagicHeader != "1020325451" || opts.TransportPacketMagicHeader != "1000-2000" {
		t.Fatalf("magic headers mismatch: %+v", opts.AmneziaWGAdvancedOptions)
	}
	if opts.SpecialPacket1 != "<b 0xf1 0xff><t 0x1a2b>" || opts.SpecialPacket5 != "<r 64>" {
		t.Fatalf("AWG 2.0 i1/i5 mismatch: i1=%q i5=%q", opts.SpecialPacket1, opts.SpecialPacket5)
	}
	if len(opts.Peers) != 1 {
		t.Fatalf("expected 1 peer, got %d", len(opts.Peers))
	}
	peer := opts.Peers[0]
	if peer.Port != 51820 || peer.PersistentKeepaliveInterval != 25 || len(peer.AllowedIPs) != 2 {
		t.Fatalf("peer mismatch: %+v", peer)
	}
}
