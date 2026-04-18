package protocol

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

// BuildServerIP 對齊 CField.getServerIP（內層明文，不含 AES 外框）。
func BuildServerIP(ip4 [4]byte, port uint16, charID int32) []byte {
	var w Writer
	w.WriteU16(SendServerIP)
	w.WriteU16(0)
	_, _ = w.b.Write(ip4[:])
	w.WriteU16(port)
	w.WriteI32(charID)
	for i := 0; i < 5; i++ {
		w.WriteU8(0)
	}
	return w.Bytes()
}

func randInt31() int32 {
	var b [4]byte
	_, _ = rand.Read(b[:])
	v := binary.LittleEndian.Uint32(b[:])
	return int32(v & 0x7fffffff)
}

// BuildCSUse 對齊 MTSCSPacket.enableCSUse。
func BuildCSUse() []byte {
	var w Writer
	w.WriteU16(SendCSUse)
	w.WriteU8(1)
	w.WriteI32(0)
	return w.Bytes()
}

// BuildTempStatsReset 對齊 CWvsContext.temporaryStats_Reset。
func BuildTempStatsReset() []byte {
	var w Writer
	w.WriteU16(SendTempStatsReset)
	return w.Bytes()
}

// DefaultSpawnForMap 依地圖給合理座標與 foothold（與真實 portal 接近，避免 (100,100) 無效導致角色不渲染）。
func DefaultSpawnForMap(mapID int32) (x, y, fh int16) {
	switch mapID {
	case 100000000: // Henesys / 射手村
		return -154, 91, 7
	default:
		return 100, 100, 0
	}
}

// BuildPendantSlotInactive 對齊 CWvsContext.pendantSlot(false)。
func BuildPendantSlotInactive() []byte {
	var w Writer
	w.WriteU16(SendPendantSlot)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildQuickSlotEmpty 對齊 CField.quickSlot(null)（flag=0，不寫 8×int）。
func BuildQuickSlotEmpty() []byte {
	var w Writer
	w.WriteU16(SendQuickSlot)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildShowChronosphere 對齊 CField.ShowChronosphere（DAY_OF_CHRONOSPHERE）。
func BuildShowChronosphere(mf, cs int32) []byte {
	var w Writer
	w.WriteU16(SendDayOfChronosphere)
	w.WriteI32(mf)
	w.WriteI32(cs)
	return w.Bytes()
}

// BuildEnableActions 對齊 CWvsContext.enableActions → updatePlayerStats(空 map, itemReaction=true, null)。
// 149 CWvsContext.java：writeLong(mask) 後尚有 SetSecondaryStatChangedPoint(byte 0)、SetBattleRecoveryInfo 開頭(byte 0)，共 2 byte，不可省略。
func BuildEnableActions() []byte {
	var w Writer
	w.WriteU16(SendUpdateStats)
	w.WriteU8(1)
	w.WriteI64(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildKeymapEmpty 對齊 CField.getKeymap（MapleKeyLayout.writeData：空鍵位時先寫 1 即結束）。
func BuildKeymapEmpty() []byte {
	var w Writer
	w.WriteU16(SendKeymap)
	w.WriteU8(1)
	return w.Bytes()
}

// BuildInventoryStatusNoop 對齊 CWvsContext.InventoryPacket.getInventoryStatus。
func BuildInventoryStatusNoop() []byte {
	var w Writer
	w.WriteU16(SendInventoryOperation)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return w.Bytes()
}

// MVPGameEnterPackets 產生 PLAYER_LOGGEDIN 後需依序送出的內層封包（明文）。
// 順序對齊 149 InterServerHandler.Loggedin：WARP→CS→TEMP→addPlayer(SPAWN)→getKeymap→pendant→quick→Chronosphere→getInventoryStatus，
// 最後送 enableActions 解鎖（官方多處失敗路徑亦會送）。
func MVPGameEnterPackets(channel1Based int, charID, accID int32, d *CreateCharData) ([][]byte, error) {
	warp, err := BuildWarpToMapCharInfo(channel1Based, charID, accID, d)
	if err != nil {
		return nil, fmt.Errorf("warp: %w", err)
	}
	sx, sy, sfh := DefaultSpawnForMap(d.MapID)
	spawn, err := BuildSpawnPlayerSelf(charID, d, sx, sy, sfh)
	if err != nil {
		return nil, fmt.Errorf("spawn: %w", err)
	}
	return [][]byte{
		warp,
		BuildCSUse(),
		BuildTempStatsReset(),
		spawn,
		BuildKeymapEmpty(),
		BuildPendantSlotInactive(),
		BuildQuickSlotEmpty(),
		BuildShowChronosphere(0, 0),
		BuildInventoryStatusNoop(),
		BuildEnableActions(),
	}, nil
}
