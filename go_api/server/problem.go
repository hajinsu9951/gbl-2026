package server

import (
	"log"
	"time"

	"gbl-api/controllers/booth"
	"gbl-api/controllers/problem"
	"gbl-api/controllers/score"

	"github.com/gin-gonic/gin"
)

// problemList: 문제 목록. 참여자에게 정답이 보이지 않게 answer는 비워서 보낸다.
// 운영자 화면에서 문제를 고칠 때는 ?with_answer=1 과 함께 부스 비밀번호를 보내야 정답이 보인다.
func problemList(c *gin.Context) {
	bid := c.Param("bid")
	problems, err := problem.GetBoothProblems(bid)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal Server Error",
		})
		return
	}

	showAnswer := false
	if c.Query("with_answer") == "1" {
		if owner, err := booth.GetBoothIdByPassword(c.GetHeader("X-Booth-Password")); err == nil && owner == bid {
			showAnswer = true
		}
	}
	if !showAnswer {
		for i := range problems {
			problems[i].Answer = ""
		}
	}

	c.JSON(200, gin.H{
		"problems": problems,
	})
}

// groupWindow: 이 시간 안에 QR 확인을 받은 학생을 '지금 함께 체험 중인 조'로 본다
const groupWindow = 30 * time.Minute

type problemSubmitRequest struct {
	UID          string   `json:"uid"`
	SubmitAnswer []string `json:"submit_answer"`
}

// problemSubmit: 채점. 부스마다 한 번만 점수를 준다.
func problemSubmit(c *gin.Context) {
	bid := c.Param("bid")
	var req problemSubmitRequest
	// 답 목록이 아예 없는 요청은 받지 않는다(빈 제출로 한 번뿐인 기회를 날리지 않게)
	if err := c.ShouldBindJSON(&req); err != nil || req.UID == "" || req.SubmitAnswer == nil {
		c.JSON(400, gin.H{
			"message": "Bad Request",
			"error":   "답안이 전달되지 않았습니다. 다시 제출해 주세요.",
		})
		return
	}
	uid := req.UID

	b, err := booth.GetBooth(bid)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "Bad Request",
		})
		return
	}

	// 운영자가 QR로 체험자 확인을 한 참여자만 풀 수 있다
	if in, err := booth.IsUidInBooth(bid, uid); err != nil || !in {
		c.JSON(403, gin.H{
			"message": "Not participated",
			"error":   "부스 운영자에게 QR을 먼저 보여 주세요.",
		})
		return
	}

	done, err := score.HasScore(bid, uid, score.TypeProblem)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"message": "Internal Server Error"})
		return
	}
	if done {
		c.JSON(409, gin.H{
			"message": "Already solved",
			"error":   "이미 이 부스의 문제를 풀었습니다.",
		})
		return
	}

	totalScore := 0
	maxScore := 0
	scores := []int{}
	items := []score.ScoreItem{}
	for i, pid := range b.ProblemOrder {
		answer := ""
		if i < len(req.SubmitAnswer) {
			answer = req.SubmitAnswer[i]
		}
		s := problem.CheckAnswer(pid, answer)
		totalScore += s
		scores = append(scores, s)
		items = append(items, score.ScoreItem{PID: pid, Score: s})
	}
	// 확인과 기록을 한 번에(제출 버튼을 두 번 눌러도 한 번만 기록)
	added, err := score.AddOnce(bid, uid, score.TypeProblem, items)
	if err != nil {
		log.Println(err)
	}
	if !added {
		c.JSON(409, gin.H{
			"message": "Already solved",
			"error":   "이미 이 부스의 문제를 풀었습니다.",
		})
		return
	}
	maxScore = problem.MaxScore(bid)

	// 함께 체험 중인 학생(최근 QR 확인)이 모두 제출했을 때만 '체험 가능'으로 돌린다.
	// 한 명이 먼저 끝냈다고 부스가 비었다고 나오지 않게 한다.
	if left, err := score.CountUnsubmitted(bid, time.Now().Add(-groupWindow)); err != nil {
		log.Println(err)
	} else if left == 0 {
		if err := booth.SetComplexity(bid, 0); err != nil {
			log.Println(err)
		}
	}

	c.JSON(200, gin.H{
		"total_score": totalScore,
		"max_score":   maxScore,
		"scores":      scores,
	})
}

type problemMakeRequest struct {
	Problems []problem.Problem `json:"problems"`
}

func problemMake(c *gin.Context) {
	bid := c.Param("bid")
	var req problemMakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "Bad Request",
		})
		return
	}

	// 질문이 빈 문제는 빼고 저장한다
	kept := make([]problem.Problem, 0, len(req.Problems))
	for _, p := range req.Problems {
		if p.Question != "" && p.Question != "(동영상)" {
			kept = append(kept, p)
		}
	}

	err := problem.MakeBoothProblems(bid, kept)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal Server Error",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "ok",
		"saved":  len(kept),
	})
}
