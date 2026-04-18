package login

import (
	"fmt"
	"strconv"

	"olafgo/internal/codec"
	"olafgo/internal/protocol"
)

// ParseLoginPassword 對應 LoginHandler.login 前段（略過 DB）。
func ParseLoginPassword(payload []byte) (loginName, password string, err error) {
	r := codec.NewReader(payload)
	if _, err = r.ReadU16(); err != nil { // opcode
		return "", "", err
	}
	// MAC 6 bytes
	for j := 0; j < 6; j++ {
		if _, err = r.ReadU8(); err != nil {
			return "", "", err
		}
	}
	if r.Remaining() < 17 {
		return "", "", r.ErrEOF("skip17")
	}
	if err = r.Skip(17); err != nil {
		return "", "", err
	}
	loginName, err = r.ReadMapleAsciiString()
	if err != nil {
		return "", "", err
	}
	password, err = r.ReadMapleAsciiString()
	if err != nil {
		return "", "", err
	}
	return loginName, password, nil
}

// ParseClientHello 對應 CLIENT_HELLO 註冊邏輯。
func ParseClientHello(payload []byte) error {
	r := codec.NewReader(payload)
	op, err := r.ReadU16()
	if err != nil {
		return err
	}
	if op != protocol.RecvClientHello {
		return fmt.Errorf("expected CLIENT_HELLO opcode")
	}
	locale, err := r.ReadU8()
	if err != nil {
		return err
	}
	if locale != protocol.LocaleTW {
		return fmt.Errorf("locale want %d got %d", protocol.LocaleTW, locale)
	}
	ver, err := r.ReadU16()
	if err != nil {
		return err
	}
	if int16(ver) != protocol.MapleVersion {
		return fmt.Errorf("version want %d got %d", protocol.MapleVersion, ver)
	}
	patchShort, err := r.ReadU16()
	if err != nil {
		return err
	}
	want, err := strconv.Atoi(protocol.MaplePatch)
	if err != nil {
		return err
	}
	if int(patchShort) != want {
		return fmt.Errorf("patch want %d got %d", want, patchShort)
	}
	return nil
}

// ParseCheckCharName 讀取創角前檢查名稱封包（opcode 後為 MapleAsciiString）。
func ParseCheckCharName(payload []byte) (name string, err error) {
	r := codec.NewReader(payload)
	if _, err = r.ReadU16(); err != nil {
		return "", err
	}
	return r.ReadMapleAsciiString()
}

// ParsePlayerLoggedInBody 對齊 InterServerHandler.Loggedin：readInt + readMacAddress(6)。
func ParsePlayerLoggedInBody(payload []byte) (charID int32, mac6 []byte, err error) {
	if len(payload) < 2+4+6 {
		return 0, nil, fmt.Errorf("PLAYER_LOGGEDIN: 過短")
	}
	r := codec.NewReader(payload)
	if _, err = r.ReadU16(); err != nil {
		return 0, nil, err
	}
	charID, err = r.ReadI32()
	if err != nil {
		return 0, nil, err
	}
	mac6, err = r.ReadN(6)
	if err != nil {
		return 0, nil, err
	}
	return charID, mac6, nil
}

// ParseCharSelectNoPic 讀取 CHAR_SELECT_NO_PIC 的 charID（opcode 後第一個 int32）。
func ParseCharSelectNoPic(payload []byte) (charID int32, err error) {
	r := codec.NewReader(payload)
	if _, err = r.ReadU16(); err != nil {
		return 0, err
	}
	return r.ReadI32()
}

// ParseInvalidDecoding 讀取 0x22 探測封包內層字串（可能為空或不合法 Big5，上層自行決定是否記錄）。
func ParseInvalidDecoding(payload []byte) (string, error) {
	r := codec.NewReader(payload)
	if _, err := r.ReadU16(); err != nil {
		return "", err
	}
	return r.ReadMapleAsciiString()
}
