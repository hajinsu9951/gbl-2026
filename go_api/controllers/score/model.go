package score

import "time"

// 점수 지급 방식
const (
	TypeQR      = "qr"      // 부스 운영자가 참여자 QR을 찍어 참여를 확인함
	TypeView    = "view"    // 참여자가 부스 소개 화면을 20초 이상 봄
	TypeProblem = "problem" // 부스 문제를 풀어 맞힘(문제별 배점)
)

// 방식별 점수(2025 GBL 규칙 그대로). 문제 점수는 문제마다 운영자가 정한 배점을 쓴다.
var FixedScore = map[string]int{
	TypeQR:   100,
	TypeView: 10,
}

// Participation: 점수 장부. 모든 점수는 이 표 하나에만 쌓는다.
type Participation struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	BID       string    `gorm:"column:bid;index" json:"bid"`
	UID       string    `gorm:"column:uid;index" json:"uid"`
	PID       string    `gorm:"column:pid" json:"pid"`
	Type      string    `gorm:"column:type;index" json:"type"` // qr, view, problem
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}
