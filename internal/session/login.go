package session

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"olafgo/internal/codec"
	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
	"olafgo/internal/protocol/character"
	"olafgo/internal/protocol/login"
)

var nextFakeCharID uint32 = 100000

var lastCreatedCharID atomic.Int32

// HandleLoginConn 送 hello 後進入加密封包迴圈（無資料庫的假登入）。
func HandleLoginConn(conn net.Conn, fixedIV bool) {
	runPacketLoop(conn, fixedIV, "", dispatch)
}

func dispatch(remote string, conn net.Conn, send *crypto.MapleAESOFB, body []byte) error {
	if len(body) < 2 {
		return fmt.Errorf("short inner packet")
	}
	op := binary.LittleEndian.Uint16(body[:2])
	switch op {
	case protocol.RecvClientHello:
		if err := login.ParseClientHello(body); err != nil {
			return fmt.Errorf("CLIENT_HELLO: %w", err)
		}
		log.Printf("%s: CLIENT_HELLO ok", remote)
		return nil

	case protocol.RecvLoginAuth:
		pkt, err := login.LoginAuth()
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, pkt); err != nil {
			return err
		}
		log.Printf("%s: LOGIN_AUTH -> LOGIN_AUTH packet", remote)
		return nil

	case protocol.RecvClientStart:
		// 149: PacketHandlerRegistrar CLIENT_START no-op
		log.Printf("%s: CLIENT_START (noop)", remote)
		return nil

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
		welcome := login.LoginWelcome()
		if err := writeFramed(conn, send, welcome); err != nil {
			return err
		}
		world := "Olaf"
		slist, err := login.ServerList(0, world, "olafgo", map[int]int{1: 0})
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, slist); err != nil {
			return err
		}
		end := login.EndOfServerList()
		if err := writeFramed(conn, send, end); err != nil {
			return err
		}
		log.Printf("%s: sent auth + serverlist", remote)
		return nil

	case protocol.RecvPong:
		log.Printf("%s: PONG", remote)
		return nil

	case protocol.RecvInvalidDecoding:
		r := codec.NewReader(body)
		if _, err := r.ReadU16(); err != nil {
			return err
		}
		msg, err := r.ReadMapleAsciiString()
		if err != nil {
			log.Printf("%s: INVALID_DECODING 0x22 (%d bytes, 字串略讀: %v)", remote, len(body), err)
			return nil
		}
		log.Printf("%s: INVALID_DECODING 0x22 probe msg=%q", remote, msg)
		return nil

	case protocol.RecvCharListReq:
		// slea.readByte(); server; channel —略過驗證，回空角色表
		cl := login.CharListEmpty(6)
		if err := writeFramed(conn, send, cl); err != nil {
			return err
		}
		log.Printf("%s: CHARLIST_REQUEST -> empty CHARLIST", remote)
		return nil

	case protocol.RecvCreateChar:
		d, err := character.Parse(body)
		if err != nil {
			return fmt.Errorf("CREATE_CHAR: %w", err)
		}
		cid := int32(atomic.AddUint32(&nextFakeCharID, 1))
		pkt, err := character.AddNewCharEntrySuccess(cid, d)
		if err != nil {
			return err
		}
		if err := writeFramed(conn, send, pkt); err != nil {
			return err
		}
		lastCreatedCharID.Store(cid)
		RegisterStoredChar(cid, 1, d)
		log.Printf("%s: CREATE_CHAR %q -> ADD_NEW_CHAR_ENTRY cid=%d job=%d", remote, d.Name, cid, d.JobID)
		return nil

	case protocol.RecvCharSelectNoPic:
		r := codec.NewReader(body)
		if _, err := r.ReadU16(); err != nil {
			return err
		}
		charID, err := r.ReadI32()
		if err != nil {
			return err
		}
		if last := lastCreatedCharID.Load(); last != 0 && charID != last {
			log.Printf("%s: CHAR_SELECT_NO_PIC cid=%d (與本連線最後創角 %d 不同)", remote, charID, last)
		}
		if _, ok := LookupStoredChar(charID); !ok {
			log.Printf("%s: CHAR_SELECT_NO_PIC cid=%d 無 registry（請先創角）；不送 SERVER_IP", remote, charID)
			return nil
		}
		ip := channelAdvertiseIP()
		port := uint16(channelAdvertisePort())
		sip := login.BuildServerIP(ip, port, charID)
		if err := writeFramed(conn, send, sip); err != nil {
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
		st := login.ServerStatus(0)
		if err := writeFramed(conn, send, st); err != nil {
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
