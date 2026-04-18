package protocol

import "time"

// GameCurrentDate 對齊 GameConstants.getCurrentDate（把 "YYYYMMDDhh" 字串串接後 Integer.parseInt；10 位數恰好 int32 可容納）。
// 149 Java 的實作是字串連接，因此 year 位於 10^6 位、month 10^4、day 10^2、hour 10^0。
func GameCurrentDate(t time.Time) int32 {
	return int32(t.Year()*1000000 + int(t.Month())*10000 + t.Day()*100 + t.Hour())
}

// PacketHelper.getTime（與 149 PacketHelper.java 一致）。
const (
	packetHelperMaxTime   int64 = 150842304000000000  // -1
	packetHelperZeroTime  int64 = 94354848000000000  // -2
	packetHelperPermanent int64 = 150841440000000000 // -3
)

func PacketHelperGetTime(real int64) int64 {
	switch real {
	case -1:
		return packetHelperMaxTime
	case -2:
		return packetHelperZeroTime
	case -3:
		return packetHelperPermanent
	default:
		return real*10000 + ftUtOffset
	}
}
