package session

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"

	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
	"olafgo/internal/protocol/game"
	"olafgo/internal/protocol/login"
)

// HandleChannelConn 頻道端：hello + AES 讀寫迴圈；進圖封包已清空，僅記錄 opcode。
func HandleChannelConn(conn net.Conn, fixedIV bool) {
	runPacketLoop(conn, fixedIV, "[ch] ", dispatchChannel)
}

func dispatchChannel(remote string, conn net.Conn, send *crypto.MapleAESOFB, body []byte) error {
	if len(body) < 2 {
		return fmt.Errorf("short inner packet")
	}
	op := binary.LittleEndian.Uint16(body[:2])
	switch op {
	case protocol.RecvClientHello:
		if err := login.ParseClientHello(body); err != nil {
			return fmt.Errorf("CLIENT_HELLO: %w", err)
		}
		log.Printf("[ch] %s: CLIENT_HELLO ok", remote)
		return nil

	case protocol.RecvLoginAuth:
		pkt, err := login.LoginAuth()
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
		cid, _, err := login.ParsePlayerLoggedInBody(body)
		if err != nil {
			return err
		}
		return SendGameEnterAfterLoggedIn("[ch] ", remote, conn, send, cid)

	case protocol.RecvUseTitle:
		// 149 PlayerHandler.UseTitle：無效道具時會送 enableActions；MVP 一律解鎖避免客戶端卡住。
		log.Printf("[ch] %s: USE_TITLE (%d bytes)", remote, len(body))
		return writeFramed(conn, send, game.BuildEnableActions())

	case protocol.RecvQuestAction:
		log.Printf("[ch] %s: QUEST_ACTION (%d bytes)", remote, len(body))
		return writeFramed(conn, send, game.BuildEnableActions())

	case protocol.RecvStolenTick:
		log.Printf("[ch] %s: STOLEN_TICK (%d bytes) noop", remote, len(body))
		return nil

	case protocol.RecvQuickSlot:
		// 149 僅在 slea.available()==32 時寫入任務欄位，不主動回包；MVP 送 enableActions 避免少數客戶端等待。
		log.Printf("[ch] %s: QUICK_SLOT (%d bytes)", remote, len(body))
		return writeFramed(conn, send, game.BuildEnableActions())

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
