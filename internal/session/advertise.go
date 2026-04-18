package session

import (
	"net"
)

// channelAdvertise 寫入 SERVER_IP 時回給客戶端的頻道位址（須為客戶端可連線之 IPv4）。
var channelAdvertise = struct {
	IP   [4]byte
	Port int
}{
	IP:   [4]byte{127, 0, 0, 1},
	Port: 7575,
}

// SetChannelAdvertise 由 main 在 listen 前設定（例如 -channel-host / -channel-port）。
func SetChannelAdvertise(host string, port int) {
	if port > 0 && port <= 65535 {
		channelAdvertise.Port = port
	}
	ip := net.ParseIP(host)
	if ip4 := ip.To4(); ip4 != nil {
		copy(channelAdvertise.IP[:], ip4)
	}
}

func channelAdvertiseIP() [4]byte   { return channelAdvertise.IP }
func channelAdvertisePort() int     { return channelAdvertise.Port }
