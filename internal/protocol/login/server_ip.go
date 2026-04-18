package login

import (
	"olafgo/internal/codec"
	"olafgo/internal/protocol"
)

// BuildServerIP 對齊 CField.getServerIP（內層明文，不含 AES 外框）。
// 為 CHAR_SELECT_NO_PIC 的回應，語意屬登入流程故放 login 子 package。
func BuildServerIP(ip4 [4]byte, port uint16, charID int32) []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendServerIP)
	w.WriteU16(0)
	w.WriteBytes(ip4[:])
	w.WriteU16(port)
	w.WriteI32(charID)
	for i := 0; i < 5; i++ {
		w.WriteU8(0)
	}
	return w.Bytes()
}
