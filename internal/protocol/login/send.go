package login

import (
	"math/rand"
	"strconv"
	"time"

	"olafgo/internal/codec"
	"olafgo/internal/protocol"
)

// LoginAuth 對應 LoginPacket.getLoginAUTH()。
func LoginAuth() ([]byte, error) {
	bg := []string{"MapLogin", "MapLogin1", "MapLogin2", "MapLogin3", "MapLogin4"}
	pick := bg[rand.Intn(len(bg))]
	now := time.Now()
	date := now.Year()*100000000 + int(now.Month())*1000000 + now.Day()*10000 + now.Hour()*100 + now.Minute()

	var w codec.Writer
	w.WriteU16(protocol.SendLoginAuth)
	if err := w.WriteMapleAsciiString(pick); err != nil {
		return nil, err
	}
	w.WriteI32(int32(date))
	return w.Bytes(), nil
}

// AuthSuccess 對應 LoginPacket.getAuthSuccessRequest（無資料庫：假帳號）。
func AuthSuccess(accountName string, accID int32, gender byte, gm bool) ([]byte, error) {
	var w codec.Writer
	w.WriteU16(protocol.SendLoginStatus)
	w.WriteU8(0)
	w.WriteI32(accID)
	w.WriteU8(gender)
	if gm {
		w.WriteU8(1)
	} else {
		w.WriteU8(0)
	}
	w.WriteU8(0)
	w.WriteI32(0)
	if err := w.WriteMapleAsciiString(accountName); err != nil {
		return nil, err
	}
	w.WriteI32(0)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteI64(0)
	w.WriteU8(0)
	w.WriteI64(0)
	w.WriteU8(0)
	return w.Bytes(), nil
}

// LoginWelcome 對應 LoginPacket.getLoginWelcome()（空 flags）。
func LoginWelcome() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendLoginWelcome)
	w.WriteU8(0)
	return w.Bytes()
}

// ServerList 對應 LoginPacket.getServerList(0, load)；load 建議至少含 channel 1。
func ServerList(worldID int, worldName, eventMsg string, channelLoad map[int]int) ([]byte, error) {
	lastCh := 1
	for i := 30; i > 0; i-- {
		if _, ok := channelLoad[i]; ok {
			lastCh = i
			break
		}
	}
	var w codec.Writer
	w.WriteU16(protocol.SendServerList)
	w.WriteU16(uint16(worldID))
	if err := w.WriteMapleAsciiString(worldName); err != nil {
		return nil, err
	}
	w.WriteU8(0) // flag
	if err := w.WriteMapleAsciiString(eventMsg); err != nil {
		return nil, err
	}
	w.WriteU16(100)
	w.WriteU16(100)
	w.WriteU8(byte(lastCh))
	for i := 1; i <= lastCh; i++ {
		load := 1200
		if v, ok := channelLoad[i]; ok {
			load = v
		}
		chName := worldName + "-" + strconv.Itoa(i)
		if err := w.WriteMapleAsciiString(chName); err != nil {
			return nil, err
		}
		w.WriteI32(int32(load))
		w.WriteU8(byte(worldID))
		w.WriteU8(byte(i - 1))
		w.WriteU8(0)
	}
	// balloons（GameConstants.getBalloons）
	balloons := []struct {
		x, y uint16
		msg  string
	}{
		{236, 122, "歡迎來到" + worldName},
		{0, 276, "禁止開外掛"},
		{196, 263, "遊戲愉快"},
	}
	w.WriteU16(uint16(len(balloons)))
	for _, b := range balloons {
		w.WriteU16(b.x)
		w.WriteU16(b.y)
		if err := w.WriteMapleAsciiString(b.msg); err != nil {
			return nil, err
		}
	}
	w.WriteI32(0)
	return w.Bytes(), nil
}

// CharNameResponse 對應 LoginPacket.charNameResponse（nameUsed=false 表示名稱可用）。
func CharNameResponse(name string, nameUsed bool) ([]byte, error) {
	var w codec.Writer
	w.WriteU16(protocol.SendCharNameResp)
	if err := w.WriteMapleAsciiString(name); err != nil {
		return nil, err
	}
	if nameUsed {
		w.WriteU8(1)
	} else {
		w.WriteU8(0)
	}
	return w.Bytes(), nil
}

// EndOfServerList 對應 LoginPacket.getEndOfServerList()。
func EndOfServerList() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendServerList)
	w.WriteU16(0xffff)
	w.WriteU8(0)
	return w.Bytes()
}

// ServerStatus 對應 LoginPacket.getServerStatus(status)。
func ServerStatus(status byte) []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendServerStatus)
	w.WriteU8(status)
	return w.Bytes()
}

// CharListEmpty 對應 LoginPacket.getCharList（0 隻角色、預設欄位）。
func CharListEmpty(charslots int) []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendCharList)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(3)
	w.WriteU8(0)
	w.WriteI32(int32(charslots))
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteReversedLong(codec.FileTimeFromMillis(time.Now().UnixMilli()))
	return w.Bytes()
}
