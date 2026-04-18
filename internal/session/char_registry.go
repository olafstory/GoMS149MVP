package session

import (
	"sync"

	"olafgo/internal/protocol"
)

// StoredChar 頻道載入用：由登入端創角時註冊（無 DB 的 MVP）。
type StoredChar struct {
	Data  *protocol.CreateCharData
	AccID int32
}

var charRegistry sync.Map // int32 (charID) -> StoredChar

// RegisterStoredChar 在 CREATE_CHAR 成功後呼叫。
func RegisterStoredChar(charID int32, accID int32, d *protocol.CreateCharData) {
	if d == nil {
		return
	}
	dc := *d
	charRegistry.Store(charID, StoredChar{Data: &dc, AccID: accID})
}

// LookupStoredChar 頻道 PLAYER_LOGGEDIN 查詢。
func LookupStoredChar(charID int32) (StoredChar, bool) {
	v, ok := charRegistry.Load(charID)
	if !ok {
		return StoredChar{}, false
	}
	s, ok := v.(StoredChar)
	return s, ok
}
