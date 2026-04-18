package protocol

import "fmt"

// ParsePlayerLoggedInBody 對齊 InterServerHandler.Loggedin：readInt + readMacAddress(6)。
func ParsePlayerLoggedInBody(payload []byte) (charID int32, mac6 []byte, err error) {
	if len(payload) < 2+4+6 {
		return 0, nil, fmt.Errorf("PLAYER_LOGGEDIN: 過短")
	}
	r := NewReader(payload)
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
