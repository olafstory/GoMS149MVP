package protocol

import (
	"bytes"
	"encoding/binary"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

// 與 149 專案 ServerConstants / LoginPacket.getHello 對齊。
const (
	MapleVersion int16 = 149
	MaplePatch         = "2"
	LocaleTW     byte  = 6
)

// FixedIVRecv / FixedIVSend 對應 ServerConstants.Use_Fixed_IV == true 時 MapleServerHandler 使用的 IV。
var FixedIVRecv = [4]byte{0x08, 0x7D, 0x9B, 0xA9}
var FixedIVSend = [4]byte{0x2C, 0xE7, 0x4D, 0x21}

func encodeBig5(s string) ([]byte, error) {
	r := transform.NewReader(bytes.NewReader([]byte(s)), traditionalchinese.Big5.NewEncoder())
	return io.ReadAll(r)
}

// BuildHello 產生 LoginPacket.getHello 內層封包（不含 Netty encoder 可能加上的 AES 外殼）。
// 149 目前 channelActive 先 writeAndFlush 再設 CLIENT_KEY，Hello 通常以「明文內層」送出。
func BuildHello(version int16, patch string, ivRecv, ivSend [4]byte) ([]byte, error) {
	patchBytes, err := encodeBig5(patch)
	if err != nil {
		return nil, err
	}
	// Java: writeShort(13 + ServerConstants.MAPLE_PATCH.length()) — String.length()（字元數）
	// Java: 13 + MAPLE_PATCH.length()（String 字元數；ASCII patch 與 utf8 符文數一致）
	first := int16(13 + utf8.RuneCountInString(patch))

	payloadAfterLen := 2 + (2 + len(patchBytes)) + 4 + 4 + 1
	buf := bytes.NewBuffer(make([]byte, 0, 2+payloadAfterLen))
	_ = binary.Write(buf, binary.LittleEndian, first)
	_ = binary.Write(buf, binary.LittleEndian, version)
	_ = binary.Write(buf, binary.LittleEndian, int16(len(patchBytes)))
	buf.Write(patchBytes)
	buf.Write(ivRecv[:])
	buf.Write(ivSend[:])
	buf.WriteByte(LocaleTW)
	return buf.Bytes(), nil
}

// DefaultHello 使用與 149 相同的版本與 patch 字串。
func DefaultHello(ivRecv, ivSend [4]byte) ([]byte, error) {
	return BuildHello(MapleVersion, MaplePatch, ivRecv, ivSend)
}
