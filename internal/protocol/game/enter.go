package game

import (
	"fmt"

	"olafgo/internal/codec"
	"olafgo/internal/protocol"
	"olafgo/internal/protocol/character"
)

// BuildCSUse 
func BuildCSUse() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendCSUse)
	w.WriteU8(1)
	w.WriteI32(0)
	return w.Bytes()
}

// BuildTempStatsReset 
func BuildTempStatsReset() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendTempStatsReset)
	return w.Bytes()
}

// DefaultSpawnForMap 依地圖給合理座標與 foothold（與真實 portal 接近，避免 (100,100) 無效導致角色不渲染）。
func DefaultSpawnForMap(mapID int32) (x, y, fh int16) {
	switch mapID {
	case 100000000: // Henesys / 弓箭手村
		return -154, 91, 7
	default:
		return 100, 100, 0
	}
}

// BuildPendantSlotInactive 
func BuildPendantSlotInactive() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendPendantSlot)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildQuickSlotEmpty 
func BuildQuickSlotEmpty() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendQuickSlot)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildShowChronosphere 
func BuildShowChronosphere(mf, cs int32) []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendDayOfChronosphere)
	w.WriteI32(mf)
	w.WriteI32(cs)
	return w.Bytes()
}

// BuildEnableActions 
func BuildEnableActions() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendUpdateStats)
	w.WriteU8(1)
	w.WriteI64(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildKeymapEmpty
func BuildKeymapEmpty() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendKeymap)
	w.WriteU8(1)
	return w.Bytes()
}

// BuildInventoryStatusNoop 
func BuildInventoryStatusNoop() []byte {
	var w codec.Writer
	w.WriteU16(protocol.SendInventoryOperation)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return w.Bytes()
}

// MVPEnterPackets 產生 PLAYER_LOGGEDIN 後需依序送出的內層封包（明文）。
// 最後送 enableActions 解鎖（官方多處失敗路徑亦會送）。
func MVPEnterPackets(channel1Based int, charID, accID int32, d *character.Data) ([][]byte, error) {
	warp, err := character.BuildWarpToMapCharInfo(channel1Based, charID, accID, d)
	if err != nil {
		return nil, fmt.Errorf("warp: %w", err)
	}
	sx, sy, sfh := DefaultSpawnForMap(d.MapID)
	spawn, err := character.BuildSpawnPlayerSelf(charID, d, sx, sy, sfh)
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
