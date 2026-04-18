package crypto

import (
	"encoding/binary"
	"encoding/hex"
	"testing"
)

// 使用者擷取之第一包：header + 7 bytes body（與 MaplePacketDecoder + 固定 IV 一致）。
func TestFixedIV_HeaderAndDecryptClientHello(t *testing.T) {
	raw, _ := hex.DecodeString("0ea909a9185e7229e97178")
	if len(raw) != 11 {
		t.Fatalf("len %d", len(raw))
	}
	hdr := binary.BigEndian.Uint32(raw[:4])
	ivRecv := []byte{0x08, 0x7D, 0x9B, 0xA9}
	recv := NewMapleAESOFB(ivRecv, 149)
	if !recv.CheckPacket(hdr) {
		t.Fatal("checkPacket")
	}
	plen := PacketLength(hdr)
	if plen != 7 {
		t.Fatalf("plen got %d want 7", plen)
	}
	body := append([]byte(nil), raw[4:4+plen]...)
	recv.Crypt(body)
	// opcode 0x0014 = CLIENT_HELLO
	if body[0] != 0x14 || body[1] != 0x00 {
		t.Fatalf("opcode got %02x %02x want 14 00", body[0], body[1])
	}
	if body[2] != 6 {
		t.Fatalf("locale got %d", body[2])
	}
	if body[3] != 0x95 || body[4] != 0x00 {
		t.Fatalf("version got %02x %02x want 95 00", body[3], body[4])
	}
	if body[5] != 0x02 || body[6] != 0x00 {
		t.Fatalf("patch got %02x %02x want 02 00", body[5], body[6])
	}
}
