package score

import (
	"sync"
	"time"

	"gbl-api/data"
	"gorm.io/gorm"
)

// 순위 계산은 1초 동안 저장해 두고 다시 쓴다. 여러 요청이 동시에 읽고 쓰므로 잠금을 건다.
var (
	mu               sync.Mutex
	userScores       = map[string]int{}
	userRank         = map[string]int{}
	lastScoresUpdate time.Time
)

// UpdateLastScoreChanged: 다음 조회 때 점수를 다시 계산하게 한다.
func UpdateLastScoreChanged() {
	mu.Lock()
	lastScoresUpdate = time.Time{}
	mu.Unlock()
}

func IsUserParticipated(bid, uid string) (bool, error) {
	db := data.GetDatabase()
	var count int64
	err := db.Model(&Participation{}).Where("bid = ? AND uid = ?", bid, uid).Count(&count).Error
	return count > 0, err
}

// HasScore: 이 참여자가 이 부스에서 이 방식으로 이미 점수를 받았는가
func HasScore(bid, uid, kind string) (bool, error) {
	db := data.GetDatabase()
	var count int64
	err := db.Model(&Participation{}).Where("bid = ? AND uid = ? AND type = ?", bid, uid, kind).Count(&count).Error
	return count > 0, err
}

// refresh: 참여자별 총점과 순위(1등부터, 동점은 같은 등수)를 다시 계산한다. mu를 잡은 채로 부른다.
func refresh() {
	if time.Since(lastScoresUpdate) <= time.Second {
		return
	}
	db := data.GetDatabase()
	var rows []Participation
	if err := db.Find(&rows).Error; err != nil {
		return
	}

	totals := make(map[string]int)
	for _, r := range rows {
		totals[r.UID] += r.Score
	}
	ranks := make(map[string]int, len(totals))
	for uid, s := range totals {
		higher := 0
		for _, o := range totals {
			if o > s {
				higher++
			}
		}
		ranks[uid] = higher + 1
	}

	userScores = totals
	userRank = ranks
	lastScoresUpdate = time.Now()
}

func GetTotalScore(uid string) (int, error) {
	mu.Lock()
	defer mu.Unlock()
	refresh()
	return userScores[uid], nil
}

// GetRank: 점수 기록이 없으면 0(순위 없음)
func GetRank(uid string) (int, error) {
	mu.Lock()
	defer mu.Unlock()
	refresh()
	return userRank[uid], nil
}

func GetRanks() map[string]int {
	mu.Lock()
	defer mu.Unlock()
	refresh()
	out := make(map[string]int, len(userRank))
	for k, v := range userRank {
		out[k] = v
	}
	return out
}

func GetScores() map[string]int {
	mu.Lock()
	defer mu.Unlock()
	refresh()
	out := make(map[string]int, len(userScores))
	for k, v := range userScores {
		out[k] = v
	}
	return out
}

// GetUserScores: 부스별 합계(부스 ID → 점수)
func GetUserScores(uid string) (map[string]int, error) {
	db := data.GetDatabase()
	var rows []Participation
	if err := db.Where("uid = ?", uid).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]int)
	for _, r := range rows {
		out[r.BID] += r.Score
	}
	return out, nil
}

// GetUserRows: 한 참여자의 점수 기록(오래된 것부터)
func GetUserRows(uid string) ([]Participation, error) {
	db := data.GetDatabase()
	var rows []Participation
	err := db.Where("uid = ?", uid).Order("id asc").Find(&rows).Error
	return rows, err
}

// GetAllRows: 전체 점수 기록(오래된 것부터)
func GetAllRows() ([]Participation, error) {
	db := data.GetDatabase()
	var rows []Participation
	err := db.Order("id asc").Find(&rows).Error
	return rows, err
}

// AddScore: 문제 점수 기록(예전 호출 이름 유지)
func AddScore(bid, uid, pid string, s int) error {
	return AddTypedScore(bid, uid, pid, TypeProblem, s)
}

func AddTypedScore(bid, uid, pid, kind string, s int) error {
	db := data.GetDatabase()
	err := db.Create(&Participation{
		BID:   bid,
		UID:   uid,
		PID:   pid,
		Type:  kind,
		Score: s,
	}).Error
	UpdateLastScoreChanged()
	return err
}

// '이미 받았는지 확인 → 기록'을 한 번에 처리해, 두 번 눌러도 점수가 두 번 들어가지 않게 한다
var claimMu sync.Mutex

type ScoreItem struct {
	PID   string
	Score int
}

// AddOnce: 이 부스에서 이 방식(kind)의 점수가 없을 때만 items를 모두 기록한다. 이미 있으면 added=false.
func AddOnce(bid, uid, kind string, items []ScoreItem) (added bool, err error) {
	claimMu.Lock()
	defer claimMu.Unlock()
	done, err := HasScore(bid, uid, kind)
	if err != nil || done {
		return false, err
	}
	for _, it := range items {
		if err := AddTypedScore(bid, uid, it.PID, kind, it.Score); err != nil {
			return true, err
		}
	}
	return true, nil
}

// CountUnsubmitted: since 이후 이 부스에서 QR 확인을 받았지만 아직 문제를 제출하지 않은 참여자 수
func CountUnsubmitted(bid string, since time.Time) (int64, error) {
	db := data.GetDatabase()
	var count int64
	done := db.Model(&Participation{}).Select("uid").Where("bid = ? AND type = ?", bid, TypeProblem)
	err := db.Model(&Participation{}).
		Where("bid = ? AND type = ? AND created_at >= ?", bid, TypeQR, since).
		Where("uid NOT IN (?)", done).
		Distinct("uid").Count(&count).Error
	return count, err
}

// DeleteBoothScores: 부스를 지울 때 그 부스 점수도 지운다
func DeleteBoothScores(bid string) error {
	db := data.GetDatabase()
	err := db.Where("bid = ?", bid).Delete(&Participation{}).Error
	UpdateLastScoreChanged()
	return err
}

// ResetAll: 모든 점수를 지운다(수업을 새로 시작할 때)
func ResetAll() error {
	db := data.GetDatabase()
	err := db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&Participation{}).Error
	UpdateLastScoreChanged()
	return err
}
