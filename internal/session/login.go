package session

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"olafgo/internal/config"
	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
	"olafgo/internal/protocol/character"
	"olafgo/internal/protocol/login"
)

var nextFakeCharID = config.FakeCharStartID

// loginDispatcher 為單一登入連線的 per-connection 狀態。
type loginDispatcher struct {
	// lastCreatedCharID 記錄本連線最近一次 CREATE_CHAR 取得的 cid，
	// 用於 CHAR_SELECT_NO_PIC 時提示「選到的不是剛創的角色」。
	// 只在此連線 goroutine 內讀寫，不需 atomic。
	lastCreatedCharID int32
}

// HandleLoginConn 送 hello 後進入加密封包迴圈（無資料庫的假登入）。
func HandleLoginConn(conn net.Conn, fixedIV bool) {
	d := &loginDispatcher{}
	runPacketLoop(conn, fixedIV, "", d.dispatch)
}

func (d *loginDispatcher) dispatch(remote string, conn net.Conn, send *crypto.MapleAESOFB, body []byte) error {
	if len(body) < 2 {
		return fmt.Errorf("short inner packet")
	}
	op := binary.LittleEndian.Uint16(body[:2])
	if handled, err := handleCommonOpcode(op, remote, "", conn, send, body); handled {
		return err
	}
	switch op {
	case protocol.RecvLoginPassword:
		user, pass, err := login.ParseLoginPassword(body)
		if err != nil {
			return fmt.Errorf("LOGIN_PASSWORD: %w", err)
		}
		log.Printf("%s: LOGIN_PASSWORD user=%q (pass len=%d)", remote, user, len(pass))

		auth, err := login.AuthSuccess(user, 1, 0, false)
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, auth); err != nil {
			return err
		}
		if err := writeFramed(conn, send, login.LoginWelcome()); err != nil {
			return err
		}
		slist, err := login.ServerList(0, config.WorldName, config.WorldEventMsg, map[int]int{1: 0})
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, slist); err != nil {
			return err
		}
		if err := writeFramed(conn, send, login.EndOfServerList()); err != nil {
			return err
		}
		log.Printf("%s: sent auth + serverlist", remote)
		return nil

	case protocol.RecvInvalidDecoding:
		msg, err := login.ParseInvalidDecoding(body)
		if err != nil {
			log.Printf("%s: INVALID_DECODING 0x22 (%d bytes, 字串略讀: %v)", remote, len(body), err)
			return nil
		}
		log.Printf("%s: INVALID_DECODING 0x22 probe msg=%q", remote, msg)
		return nil

	case protocol.RecvCharListReq:
		// slea.readByte(); server; channel —略過驗證，回空角色表
		if err := writeFramed(conn, send, login.CharListEmpty(6)); err != nil {
			return err
		}
		log.Printf("%s: CHARLIST_REQUEST -> empty CHARLIST", remote)
		return nil

	case protocol.RecvCreateChar:
		c, err := character.Parse(body)
		if err != nil {
			return fmt.Errorf("CREATE_CHAR: %w", err)
		}
		cid := int32(atomic.AddUint32(&nextFakeCharID, 1))
		pkt, err := character.AddNewCharEntrySuccess(cid, c)
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, pkt); err != nil {
			return err
		}
		d.lastCreatedCharID = cid
		RegisterStoredChar(cid, 1, c)
		log.Printf("%s: CREATE_CHAR %q -> ADD_NEW_CHAR_ENTRY cid=%d job=%d", remote, c.Name, cid, c.JobID)
		return nil

	case protocol.RecvCharSelectNoPic:
		charID, err := login.ParseCharSelectNoPic(body)
		if err != nil {
			return err
		}
		if d.lastCreatedCharID != 0 && charID != d.lastCreatedCharID {
			log.Printf("%s: CHAR_SELECT_NO_PIC cid=%d (與本連線最後創角 %d 不同)", remote, charID, d.lastCreatedCharID)
		}
		if _, ok := LookupStoredChar(charID); !ok {
			log.Printf("%s: CHAR_SELECT_NO_PIC cid=%d 無 registry（請先創角）；不送 SERVER_IP", remote, charID)
			return nil
		}
		ip := channelAdvertiseIP()
		port := uint16(channelAdvertisePort())
		if err := writeFramed(conn, send, login.BuildServerIP(ip, port, charID)); err != nil {
			return err
		}
		log.Printf("%s: CHAR_SELECT_NO_PIC cid=%d -> SERVER_IP %d.%d.%d.%d:%d", remote, charID, ip[0], ip[1], ip[2], ip[3], port)
		return nil

	case protocol.RecvCheckCharName:
		name, err := login.ParseCheckCharName(body)
		if err != nil {
			return fmt.Errorf("CHECK_CHAR_NAME: %w", err)
		}
		// 假伺服器：一律允許此名稱（與 CheckCharName 在可創角時 nameUsed=false 一致）
		resp, err := login.CharNameResponse(name, false)
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, resp); err != nil {
			return err
		}
		log.Printf("%s: CHECK_CHAR_NAME %q -> available", remote, name)
		return nil

	case protocol.RecvServerStatusQ:
		if err := writeFramed(conn, send, login.ServerStatus(0)); err != nil {
			return err
		}
		log.Printf("%s: recv 0x0040 -> SERVERSTATUS(0)", remote)
		return nil

	case protocol.RecvClientProbe3E:
		// 客戶端探測／版本相關封包，149 無對應註冊；不回應多數客戶端仍可繼續
		log.Printf("%s: recv 0x003E (%d bytes, noop)", remote, len(body))
		return nil

	case protocol.RecvPlayerLoggedIn:
		cid, _, err := login.ParsePlayerLoggedInBody(body)
		if err != nil {
			return err
		}
		log.Printf("%s: PLAYER_LOGGEDIN（連線看起來像頻道；進圖邏輯待重寫）", remote)
		return SendGameEnterAfterLoggedIn("", remote, conn, send, cid)

	default:
		log.Printf("%s: unhandled recv opcode 0x%04x (%d bytes)", remote, op, len(body))
		return nil
	}
}
