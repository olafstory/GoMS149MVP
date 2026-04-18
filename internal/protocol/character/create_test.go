package character

import (
	"encoding/binary"
	"testing"

	"olafgo/internal/codec"
	"olafgo/internal/protocol"
)

// 模擬冒險家創角 43 bytes（與使用者 log 長度一致：名稱 6 字元 ASCII）。
func TestParseCreateChar_Adventurer43(t *testing.T) {
	var w codec.Writer
	w.WriteU16(protocol.RecvCreateChar)
	if err := w.WriteMapleAsciiString("abcdef"); err != nil {
		t.Fatal(err)
	}
	w.WriteI32(1) // job_type 冒險家
	w.WriteU16(0)
	w.WriteU8(0) // gender
	w.WriteU8(0) // skin
	w.WriteU8(0) // unk
	w.WriteI32(20000)
	w.WriteI32(30000)
	w.WriteI32(1040002) // top
	w.WriteI32(1060026) // bottom
	w.WriteI32(1070027) // shoes
	w.WriteI32(1302000) // weapon
	raw := w.Bytes()
	if len(raw) != 43 {
		t.Fatalf("test payload len %d want 43", len(raw))
	}
	d, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "abcdef" || d.JobID != 0 || d.Top != 1040002 {
		t.Fatalf("%+v", d)
	}
	out, err := AddNewCharEntrySuccess(100001, d)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint16(out[:2]) != protocol.SendAddNewCharEntry {
		t.Fatalf("opcode %x", out[:2])
	}
	if out[2] != 0 {
		t.Fatal("worked flag")
	}
	if len(out) < 200 {
		t.Fatalf("packet too short %d", len(out))
	}
}
