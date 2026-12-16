package problem

import (
	"strings"

	"gbl-api/controllers/booth"
	"gbl-api/data"

	"github.com/lib/pq"
)

// GetBoothProblems: 부스 문제를 운영자가 저장한 순서(ProblemOrder)대로 돌려준다
func GetBoothProblems(bid string) ([]Problem, error) {
	var problems []Problem
	db := data.GetDatabase()

	if err := db.Where("bid = ?", bid).Find(&problems).Error; err != nil {
		return nil, err
	}

	b, err := booth.GetBooth(bid)
	if err != nil || len(b.ProblemOrder) == 0 {
		return problems, nil
	}
	byID := make(map[string]Problem, len(problems))
	for _, p := range problems {
		byID[p.PID] = p
	}
	ordered := make([]Problem, 0, len(problems))
	for _, pid := range b.ProblemOrder {
		if p, ok := byID[pid]; ok {
			ordered = append(ordered, p)
		}
	}
	return ordered, nil
}

// MakeBoothProblems: 예전 문제를 지우고 새 문제로 바꾼다. 문제 순서도 새로 쓴다.
func MakeBoothProblems(bid string, problems []Problem) error {
	db := data.GetDatabase()

	var b booth.Booth
	if err := db.Where("bid = ?", bid).First(&b).Error; err != nil {
		return err
	}

	if err := removeOldProblems(bid); err != nil {
		return err
	}

	order := make([]string, 0, len(problems))
	for _, p := range problems {
		p.BID = bid
		if err := db.Create(&p).Error; err != nil { // PID는 BeforeCreate에서 정함
			return err
		}
		order = append(order, p.PID)
	}

	// 문제 순서 칸만 쓴다(그 사이 추가된 체험자 목록을 덮어쓰지 않게)
	return db.Model(&booth.Booth{}).Where("bid = ?", bid).Update("problem_order", pq.StringArray(order)).Error
}

func removeOldProblems(bid string) error {
	db := data.GetDatabase()
	return db.Where("bid = ?", bid).Delete(Problem{}).Error
}

// normalize: 띄어쓰기와 대소문자 차이는 같은 답으로 본다
func normalize(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), ""))
}

// CheckAnswer: 맞으면 배점, 틀리거나 문제가 없으면 0
func CheckAnswer(pid, answer string) int {
	var problem Problem
	db := data.GetDatabase()

	if err := db.Where("pid = ?", pid).First(&problem).Error; err != nil {
		return 0
	}
	if strings.TrimSpace(problem.Answer) == "" {
		return 0
	}
	if normalize(problem.Answer) == normalize(answer) {
		return problem.Score
	}
	return 0
}

// MaxScore: 부스 문제 배점 합계
func MaxScore(bid string) int {
	problems, err := GetBoothProblems(bid)
	if err != nil {
		return 0
	}
	total := 0
	for _, p := range problems {
		total += p.Score
	}
	return total
}
