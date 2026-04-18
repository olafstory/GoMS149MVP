package session

import (
	"fmt"
	"log"
	"net"

	"olafgo/internal/crypto"
	"olafgo/internal/protocol"
)

// SendGameEnterAfterLoggedIn 送 MVP 進圖封包：WARP_TO_MAP（含 CharacterInfo）、CS_USE、TEMP_STATS_RESET、SPAWN_PLAYER。
// 角色資料須由登入端 CREATE_CHAR 註冊於 charRegistry；頻道編號固定為 1（channel-1=0）。
func SendGameEnterAfterLoggedIn(logPrefix, remote string, conn net.Conn, send *crypto.MapleAESOFB, charID int32) error {
	st, ok := LookupStoredChar(charID)
	if !ok || st.Data == nil {
		log.Printf("%s%s: PLAYER_LOGGEDIN cid=%d 無本地角色資料（請先於登入埠創角並選角）", logPrefix, remote, charID)
		return fmt.Errorf("unknown character %d", charID)
	}
	pkts, err := protocol.MVPGameEnterPackets(1, charID, st.AccID, st.Data)
	if err != nil {
		return err
	}
	for _, pkt := range pkts {
		if err := writeFramed(conn, send, pkt); err != nil {
			return err
		}
	}
	log.Printf("%s%s: PLAYER_LOGGEDIN cid=%d MVP 進圖封包已送出（%d：WARP/CS/TEMP/SPAWN/KEYMAP/PENDANT/QUICK/CHRONO/INV/ENABLE）", logPrefix, remote, charID, len(pkts))
	return nil
}
