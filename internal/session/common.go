package session

import (
	"fmt"
	"log"
	"net"

	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
	"olafgo/internal/protocol/login"
)

// handleCommonOpcode 處理 login 與 channel 兩端共用的握手/心跳 opcode。
// handled=false 表示此 opcode 不屬於共用清單，呼叫端應繼續自己的 switch。
func handleCommonOpcode(op uint16, remote, prefix string, conn net.Conn, send *crypto.MapleAESOFB, body []byte) (handled bool, err error) {
	switch op {
	case protocol.RecvClientHello:
		if err := login.ParseClientHello(body); err != nil {
			return true, fmt.Errorf("CLIENT_HELLO: %w", err)
		}
		log.Printf("%s%s: CLIENT_HELLO ok", prefix, remote)
		return true, nil

	case protocol.RecvLoginAuth:
		pkt, err := login.LoginAuth()
		if err != nil {
			return true, err
		}
		if err := writeFramed(conn, send, pkt); err != nil {
			return true, err
		}
		log.Printf("%s%s: LOGIN_AUTH -> LOGIN_AUTH packet", prefix, remote)
		return true, nil

	case protocol.RecvClientStart:
		// 149 PacketHandlerRegistrar CLIENT_START no-op
		log.Printf("%s%s: CLIENT_START (noop)", prefix, remote)
		return true, nil

	case protocol.RecvPong:
		log.Printf("%s%s: PONG", prefix, remote)
		return true, nil
	}
	return false, nil
}
