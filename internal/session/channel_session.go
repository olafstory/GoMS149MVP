package session

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"

	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
)

// HandleChannelConn 頻道端：hello + AES 讀寫迴圈；進圖封包已清空，僅記錄 opcode。
func HandleChannelConn(conn net.Conn, fixedIV bool) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()

	var ivRecv, ivSend [4]byte
	if fixedIV {
		ivRecv = protocol.FixedIVRecv
		ivSend = protocol.FixedIVSend
	} else {
		if _, err := io.ReadFull(conn, ivRecv[:]); err != nil {
			log.Printf("[ch] %s: read iv recv: %v", remote, err)
			return
		}
		if _, err := io.ReadFull(conn, ivSend[:]); err != nil {
			log.Printf("[ch] %s: read iv send: %v", remote, err)
			return
		}
	}

	hello, err := protocol.DefaultHello(ivRecv, ivSend)
	if err != nil {
		log.Printf("[ch] %s: hello: %v", remote, err)
		return
	}
	if _, err := conn.Write(hello); err != nil {
		log.Printf("[ch] %s: write hello: %v", remote, err)
		return
	}
	log.Printf("[ch] %s: sent hello", remote)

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
				log.Printf("[ch] %s: read: %v", remote, err)
			}
			return
		}
		for {
			if len(buf) < 4 {
				break
			}
			hdr := binary.BigEndian.Uint32(buf[:4])
			if !recvCipher.CheckPacket(hdr) {
				log.Printf("[ch] %s: bad packet header %08x", remote, hdr)
				return
			}
			plen := crypto.PacketLength(hdr)
			if plen < 2 || plen > 65535 {
				log.Printf("[ch] %s: invalid inner length %d", remote, plen)
				return
			}
			if len(buf) < 4+plen {
				break
			}
			body := make([]byte, plen)
			copy(body, buf[4:4+plen])
			buf = buf[4+plen:]
			recvCipher.Crypt(body)
			if err := dispatchChannel(remote, conn, sendCipher, body); err != nil {
				log.Printf("[ch] %s: %v", remote, err)
				return
			}
		}
	}
}

func dispatchChannel(remote string, conn net.Conn, send *crypto.MapleAESOFB, body []byte) error {
	if len(body) < 2 {
		return fmt.Errorf("short inner packet")
	}
	op := binary.LittleEndian.Uint16(body[:2])
	switch op {
	case protocol.RecvClientHello:
		if err := protocol.ParseClientHello(body); err != nil {
			return fmt.Errorf("CLIENT_HELLO: %w", err)
		}
		log.Printf("[ch] %s: CLIENT_HELLO ok", remote)
		return nil

	case protocol.RecvLoginAuth:
		pkt, err := protocol.LoginAuth()
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, pkt); err != nil {
			return err
		}
		log.Printf("[ch] %s: LOGIN_AUTH -> LOGIN_AUTH packet", remote)
		return nil

	case protocol.RecvClientStart:
		log.Printf("[ch] %s: CLIENT_START (noop)", remote)
		return nil

	case protocol.RecvPong:
		log.Printf("[ch] %s: PONG", remote)
		return nil

	case protocol.RecvPlayerLoggedIn:
		cid, _, err := protocol.ParsePlayerLoggedInBody(body)
		if err != nil {
			return err
		}
		return SendGameEnterAfterLoggedIn("[ch] ", remote, conn, send, cid)

	case protocol.RecvUseTitle:
		// 149 PlayerHandler.UseTitle：無效道具時會送 enableActions；MVP 一律解鎖避免客戶端卡住。
		log.Printf("[ch] %s: USE_TITLE (%d bytes)", remote, len(body))
		return writeFramed(conn, send, protocol.BuildEnableActions())

	case protocol.RecvQuestAction:
		log.Printf("[ch] %s: QUEST_ACTION (%d bytes)", remote, len(body))
		return writeFramed(conn, send, protocol.BuildEnableActions())

	case protocol.RecvStolenTick:
		log.Printf("[ch] %s: STOLEN_TICK (%d bytes) noop", remote, len(body))
		return nil

	case protocol.RecvQuickSlot:
		// 149 僅在 slea.available()==32 時寫入任務欄位，不主動回包；MVP 送 enableActions 避免少數客戶端等待。
		log.Printf("[ch] %s: QUICK_SLOT (%d bytes)", remote, len(body))
		return writeFramed(conn, send, protocol.BuildEnableActions())

	case protocol.RecvProbe1A0:
		log.Printf("[ch] %s: recv 0x01A0 (%d bytes) noop", remote, len(body))
		return nil

	case protocol.RecvClientPostLoginBlob:
		log.Printf("[ch] %s: recv 0x0044 (%d bytes) -> noop", remote, len(body))
		return nil

	case protocol.RecvChangeKeymap:
		log.Printf("[ch] %s: CHANGE_KEYMAP (%d bytes) -> noop", remote, len(body))
		return nil

	default:
		log.Printf("[ch] %s: unhandled recv opcode 0x%04x (%d bytes)", remote, op, len(body))
		return nil
	}
}
