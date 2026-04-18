package codec

import "time"

// PacketHelper FT_UT_OFFSET。
const ftUtOffset int64 = 116444592000000000

// PacketHelper 時間常數
const (
	MaxTime   int64 = 150842304000000000 // -1
	ZeroTime  int64 = 94354848000000000  // -2
	Permanent int64 = 150841440000000000 // -3
)

// FileTimeFromMillis 用 writeReversedLong 的 FILETIME 轉換。
func FileTimeFromMillis(ms int64) int64 {
	return ms*10000 + ftUtOffset
}

// GameCurrentDate （把 "YYYYMMDDhh" 字串串接後 Integer.parseInt）。
func GameCurrentDate(t time.Time) int32 {
	return int32(t.Year()*1000000 + int(t.Month())*10000 + t.Day()*100 + t.Hour())
}

func PacketHelperGetTime(real int64) int64 {
	switch real {
	case -1:
		return MaxTime
	case -2:
		return ZeroTime
	case -3:
		return Permanent
	default:
		return real*10000 + ftUtOffset
	}
}
