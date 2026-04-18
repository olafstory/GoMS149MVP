package session

import (
	"encoding/binary"
	"io"
	"log"
	"net"

	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
)

// dispatcherFunc 處理單一明文內層封包；錯誤回傳會中斷連線。
type dispatcherFunc func(remote string, conn net.Conn, send *crypto.MapleAESOFB, body []byte) error

// runPacketLoop 送 hello 後進入 AES 加密封包迴圈，login 與 channel 共用。
func runPacketLoop(conn net.Conn, fixedIV bool, logPrefix string, dispatch dispatcherFunc) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()

	var ivRecv, ivSend [4]byte
	if fixedIV {
		ivRecv = protocol.FixedIVRecv
		ivSend = protocol.FixedIVSend
	} else {
		if _, err := io.ReadFull(conn, ivRecv[:]); err != nil {
			log.Printf("%s%s: read iv recv: %v", logPrefix, remote, err)
			return
		}
		if _, err := io.ReadFull(conn, ivSend[:]); err != nil {
			log.Printf("%s%s: read iv send: %v", logPrefix, remote, err)
			return
		}
	}

	hello, err := protocol.DefaultHello(ivRecv, ivSend)
	if err != nil {
		log.Printf("%s%s: hello: %v", logPrefix, remote, err)
		return
	}
	if _, err := conn.Write(hello); err != nil {
		log.Printf("%s%s: write hello: %v", logPrefix, remote, err)
		return
	}
	log.Printf("%s%s: sent hello", logPrefix, remote)

	recvCipher := crypto.NewMapleAESOFB(ivRecv[:], protocol.MapleVersion)
	u := uint16(0xFFFF) - uint16(protocol.MapleVersion)
	sendCipher := crypto.NewMapleAESOFB(ivSend[:], int16(u))

	buf := make([]byte, 0, 65536)
	tmp := make([]byte, 8192)
	for {
		n, err := conn.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			if err != io.EOF {
				log.Printf("%s%s: read: %v", logPrefix, remote, err)
			}
			return
		}
		for {
			if len(buf) < 4 {
				break
			}
			hdr := binary.BigEndian.Uint32(buf[:4])
			if !recvCipher.CheckPacket(hdr) {
				log.Printf("%s%s: bad packet header %08x", logPrefix, remote, hdr)
				return
			}
			plen := crypto.PacketLength(hdr)
			if plen < 2 || plen > 65535 {
				log.Printf("%s%s: invalid inner length %d", logPrefix, remote, plen)
				return
			}
			if len(buf) < 4+plen {
				break
			}
			body := make([]byte, plen)
			copy(body, buf[4:4+plen])
			buf = buf[4+plen:]
			recvCipher.Crypt(body)
			if err := dispatch(remote, conn, sendCipher, body); err != nil {
				log.Printf("%s%s: %v", logPrefix, remote, err)
				return
			}
		}
	}
}

func writeFramed(conn net.Conn, send *crypto.MapleAESOFB, pkt []byte) error {
	_, err := conn.Write(crypto.EncodeFramed(send, pkt))
	return err
}
