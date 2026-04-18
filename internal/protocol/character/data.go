package character

// Data 由客戶端 CREATE_CHAR（0x1D）解析，供組 ADD_NEW_CHAR_ENTRY。
type Data struct {
	Name        string
	JobType     int32
	Subcategory int16
	Gender      byte
	SkinColor   byte
	Face, Hair  int32
	DemonMark   int32
	Top, Bottom int32
	Cape, Shoes int32
	Weapon      int32
	Shield      int32
	Resistance  bool
	Mercedes    bool
	Demon       bool
	Phantom     bool
	JobID       int16
	MapID       int32
}

// JobMeta 對應 CREATE_CHAR job_type → (起始職業, 起始地圖, 解析分支旗標)。
type JobMeta struct {
	JobID      int16
	MapID      int32
	Resistance bool
	Mercedes   bool
	Demon      bool
	Phantom    bool
}

var jobMetaByType = map[int32]JobMeta{
	0:  {JobID: 3000, MapID: 931000000, Resistance: true},
	1:  {JobID: 0, MapID: 100000000},
	2:  {JobID: 1000, MapID: 130030000},
	3:  {JobID: 2000, MapID: 914000000},
	4:  {JobID: 2001, MapID: 900010000},
	5:  {JobID: 2002, MapID: 910150000, Mercedes: true},
	6:  {JobID: 3001, MapID: 931050310, Demon: true},
	7:  {JobID: 2003, MapID: 915000000, Phantom: true},
	8:  {JobID: 0, MapID: 103050900},
	9:  {JobID: 5000, MapID: 913070000},
	10: {JobID: 0, MapID: 743020100},
	13: {JobID: 0, MapID: 3000600},
}

func jobTypeMeta(t int32) (JobMeta, bool) {
	m, ok := jobMetaByType[t]
	return m, ok
}

func isSeparatedSP(job int16) bool {
	j := int32(job)
	return j/1000 == 3 || (j/100 == 22 || j == 2001) || (j/100 == 23 || j == 2002) ||
		(j/100 == 24 || j == 2003) || (j/100 == 51 || j == 5000)
}

func isDemonJob(job int16) bool {
	j := int(job)
	return j == 3001 || (j >= 3100 && j <= 3112)
}

func isMercedesJob(job int16) bool {
	j := int(job)
	return j == 2002 || (j >= 2300 && j <= 2312)
}
