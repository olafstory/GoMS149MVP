package codec

import (
	"bytes"
	"encoding/binary"
	"io"

	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

// Writer 小端 Maple 封包（字串採 Big5，與 MaplePacketLittleEndianWriter 的 Charset 註解一致）。
type Writer struct {
	b bytes.Buffer
}

func (w *Writer) Bytes() []byte { return w.b.Bytes() }

// WriteBytes 寫入原始位元組，未加任何長度前綴（BuildServerIP 等需直寫 IP 的情境）。
func (w *Writer) WriteBytes(p []byte) { _, _ = w.b.Write(p) }

func (w *Writer) WriteU8(v byte) { w.b.WriteByte(v) }

func (w *Writer) WriteU16(v uint16) { _ = binary.Write(&w.b, binary.LittleEndian, v) }
func (w *Writer) WriteU32(v uint32) { _ = binary.Write(&w.b, binary.LittleEndian, v) }
func (w *Writer) WriteU64(v uint64) { _ = binary.Write(&w.b, binary.LittleEndian, v) }

func (w *Writer) WriteI16(v int16) { _ = binary.Write(&w.b, binary.LittleEndian, v) }
func (w *Writer) WriteI32(v int32) { _ = binary.Write(&w.b, binary.LittleEndian, v) }
func (w *Writer) WriteI64(v int64) { _ = binary.Write(&w.b, binary.LittleEndian, v) }

// WriteFixedASCII15 對齊 MaplePacketLittleEndianWriter.writeAsciiString(s, 15)（addCharStats 角色名）。
func (w *Writer) WriteFixedASCII15(name string) {
	b := []byte(name)
	if len(b) > 15 {
		b = b[:15]
	}
	_, _ = w.b.Write(b)
	for i := len(b); i < 15; i++ {
		w.b.WriteByte(0)
	}
}

// WriteMapleAsciiStringASCII 對齊 writeMapleAsciiString（長度前綴 + US-ASCII 內容，用於裝備 owner 等）。
func (w *Writer) WriteMapleAsciiStringASCII(s string) {
	w.WriteU16(uint16(len(s)))
	_, _ = w.b.Write([]byte(s))
}

func (w *Writer) WriteMapleAsciiString(s string) error {
	enc, err := io.ReadAll(transform.NewReader(bytes.NewReader([]byte(s)), traditionalchinese.Big5.NewEncoder()))
	if err != nil {
		return err
	}
	w.WriteU16(uint16(len(enc)))
	_, err = w.b.Write(enc)
	return err
}

// WriteReversedLong 對應 MaplePacketLittleEndianWriter.writeReversedLong(long)。
// 簽章採 int64 與 Java 一致，傳負值（如 -2 代表 none part-time）不需呼叫端先轉 uint64。
func (w *Writer) WriteReversedLong(v int64) {
	u := uint64(v)
	w.b.WriteByte(byte((u >> 32) & 0xff))
	w.b.WriteByte(byte((u >> 40) & 0xff))
	w.b.WriteByte(byte((u >> 48) & 0xff))
	w.b.WriteByte(byte((u >> 56) & 0xff))
	w.b.WriteByte(byte(u & 0xff))
	w.b.WriteByte(byte((u >> 8) & 0xff))
	w.b.WriteByte(byte((u >> 16) & 0xff))
	w.b.WriteByte(byte((u >> 24) & 0xff))
}
