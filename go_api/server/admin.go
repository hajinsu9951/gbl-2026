package server

import (
	"crypto/subtle"
	"log"
	"sort"

	"gbl-api/config"
	"gbl-api/controllers/booth"
	"gbl-api/controllers/problem"
	"gbl-api/controllers/score"
	"gbl-api/controllers/user"

	"github.com/gin-gonic/gin"
)

// MasterAuth: 전체 관리자만 쓰는 API. 요청 머리말 X-Master-Password 가 MASTER_PASSWORD 와 같아야 한다.
func MasterAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		want := config.Getenv("MASTER_PASSWORD")
		got := c.GetHeader("X-Master-Password")
		if want == "" {
			c.AbortWithStatusJSON(500, gin.H{"error": "서버에 MASTER_PASSWORD 가 설정되지 않았습니다."})
			return
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 {
			c.AbortWithStatusJSON(401, gin.H{"error": "전체 관리자 비밀번호가 맞지 않습니다."})
			return
		}
		c.Next()
	}
}

// masterCheck: 비밀번호 확인만
func masterCheck(c *gin.Context) {
	c.JSON(200, gin.H{"success": true})
}

// adminBooths: 부스 코드별 부스 상태(만들었는지, 참여자 수, 문제 수)
func adminBooths(c *gin.Context) {
	pws, err := booth.GetPasswords()
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}
	type item struct {
		Code         string `json:"code"`
		BID          string `json:"bid"`
		Created      bool   `json:"created"`
		Name         string `json:"name"`
		Part         string `json:"part"`
		TimeSlot     string `json:"time_slot"`
		Complexity   int    `json:"complexity"`
		Participants int    `json:"participants"`
		Problems     int    `json:"problems"`
	}
	out := make([]item, 0, len(pws))
	for _, p := range pws {
		it := item{Code: p.Password, BID: p.BID}
		if b, err := booth.GetBooth(p.BID); err == nil {
			it.Created = true
			it.Name = b.Name
			it.Part = b.Part
			it.TimeSlot = b.TimeSlot
			it.Complexity = b.Complexity
			it.Participants = len(b.UIDs)
			it.Problems = len(b.ProblemOrder)
		}
		out = append(out, it)
	}
	c.JSON(200, gin.H{"booths": out})
}

// adminScores: 참여자별 점수(방식별 합계)
func adminScores(c *gin.Context) {
	rows, err := score.GetAllRows()
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}
	type item struct {
		UID     string `json:"uid"`
		Name    string `json:"name"`
		Rank    int    `json:"rank"`
		Total   int    `json:"total"`
		QR      int    `json:"qr"`
		View    int    `json:"view"`
		Problem int    `json:"problem"`
		Booths  int    `json:"booths"`
	}
	byUID := map[string]*item{}
	boothsOf := map[string]map[string]bool{}
	for _, r := range rows {
		it, ok := byUID[r.UID]
		if !ok {
			name, _ := user.GetNameFromUID(r.UID)
			it = &item{UID: r.UID, Name: name}
			byUID[r.UID] = it
			boothsOf[r.UID] = map[string]bool{}
		}
		it.Total += r.Score
		switch r.Type {
		case score.TypeQR:
			it.QR += r.Score
		case score.TypeView:
			it.View += r.Score
		default:
			it.Problem += r.Score
		}
		boothsOf[r.UID][r.BID] = true
	}
	ranks := score.GetRanks()
	out := make([]item, 0, len(byUID))
	for uid, it := range byUID {
		it.Rank = ranks[uid]
		it.Booths = len(boothsOf[uid])
		out = append(out, *it)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Name < out[j].Name
	})
	c.JSON(200, gin.H{
		"scores": out,
		"rules": gin.H{
			"qr":      score.FixedScore[score.TypeQR],
			"view":    score.FixedScore[score.TypeView],
			"problem": "문제별 배점(운영자가 정함)",
		},
	})
}

// adminResetScores: 모든 점수를 지운다. 부스 참여자 목록과 혼잡도도 처음으로 돌린다.
func adminResetScores(c *gin.Context) {
	if err := score.ResetAll(); err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}
	booths, _ := booth.GetBooths()
	for _, b := range booths {
		if err := booth.ClearUsers(b.BID); err != nil {
			log.Println(err)
		}
	}
	c.JSON(200, gin.H{"status": "ok"})
}

// adminProblems: 한 부스의 문제(정답 포함)
func adminProblems(c *gin.Context) {
	problems, err := problem.GetBoothProblems(c.Param("bid"))
	if err != nil {
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}
	c.JSON(200, gin.H{"problems": problems})
}
