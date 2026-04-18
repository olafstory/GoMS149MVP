package protocol

// 與 149 專案 ServerConstants / LoginPacket.getHello 對齊。
const (
	MapleVersion int16 = 149
	MaplePatch         = "2"
	LocaleTW     byte  = 6
)

// FixedIVRecv / FixedIVSend 對應 ServerConstants.Use_Fixed_IV == true 時 MapleServerHandler 使用的 IV。
var FixedIVRecv = [4]byte{0x08, 0x7D, 0x9B, 0xA9}
var FixedIVSend = [4]byte{0x2C, 0xE7, 0x4D, 0x21}
