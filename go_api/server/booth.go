package server

import (
	"errors"
	"log"
	"strings"

	"gbl-api/controllers/booth"
	"gbl-api/controllers/problem"
	"gbl-api/controllers/score"
	"gbl-api/data"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type makeBoothRequest struct {
	BID          string `json:"bid" binding:"required"`
	Name         string `json:"name" binding:"required"`
	Description  string `json:"description" binding:"required"`
	Part         string `json:"part" binding:"required"`
	VideoURL     string `json:"video_url"`
	ThumbnailURL string `json:"thumbnail_url" binding:"required"`
	PosterURL    string `json:"poster_url"`
	TimeSlot     string `json:"time_slot" binding:"required"`
}

// makeBooth: 운영자가 부스를 처음 만든다. 부스 비밀번호로 받은 bid만 만들 수 있고, 한 번만 만든다.
func makeBooth(c *gin.Context) {
	var req makeBoothRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "Invalid request",
			"error":   "빠진 항목이 있습니다.",
		})
		return
	}

	hasPassword, err := booth.HasBoothPasswordByBID(req.BID)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}
	if !hasPassword {
		c.JSON(404, gin.H{
			"message": "Booth password not found",
			"error":   "등록되지 않은 부스입니다. 다시 로그인해 주세요.",
		})
		return
	}

	if _, err := booth.GetBooth(req.BID); err == nil {
		c.JSON(409, gin.H{
			"message": "Booth already exists",
			"error":   "이미 만든 부스입니다.",
		})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println(err)
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}

	newBooth := booth.Booth{
		BID:          req.BID,
		Name:         req.Name,
		Description:  req.Description,
		Part:         req.Part,
		VideoURL:     req.VideoURL,
		ThumbnailURL: req.ThumbnailURL,
		PosterURL:    req.PosterURL,
		TimeSlot:     strings.ToUpper(req.TimeSlot),
	}
	if err := booth.MakeBooth(newBooth); err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}

	c.JSON(200, gin.H{
		"status": "ok",
	})
}

func getBooths(c *gin.Context) {
	booths, err := booth.GetBooths()
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}
	// 참여자 uid 목록은 바깥에 내보내지 않는다
	for i := range booths {
		booths[i].UIDs = nil
	}
	c.JSON(200, gin.H{
		"boothlist": booths,
	})
}

func getBooth(c *gin.Context) {
	bid := c.Param("bid")
	b, err := booth.GetBooth(bid)
	if err != nil {
		c.JSON(404, gin.H{
			"message": "Booth not found",
		})
		return
	}
	type boothView struct {
		booth.Booth
		Participants int `json:"participants"`
	}
	v := boothView{Booth: b, Participants: len(b.UIDs)}
	v.UIDs = nil
	c.JSON(200, v)
}

type checkBoothRequest struct {
	BID string `json:"bid"`
	UID string `json:"uid"`
}

// checkBooth: 참여자가 이 부스에서 무엇을 했는지 알려 준다
// participate: 운영자가 QR로 참여를 확인함 / viewed: 소개 화면 점수 받음 / solved: 문제를 풂
func checkBooth(c *gin.Context) {
	var req checkBoothRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}

	p, err := booth.IsUidInBooth(req.BID, req.UID)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}
	viewed, _ := score.HasScore(req.BID, req.UID, score.TypeView)
	solved, _ := score.HasScore(req.BID, req.UID, score.TypeProblem)
	problems, _ := problem.GetBoothProblems(req.BID)

	c.JSON(200, gin.H{
		"participate":  p,
		"viewed":       viewed,
		"solved":       solved,
		"has_problems": len(problems) > 0,
	})
}

// removeBoothAll: 부스와 그 부스의 문제·점수를 함께 지운다
func removeBoothAll(bid string) error {
	if err := booth.DeleteBooth(bid); err != nil {
		return err
	}
	db := data.GetDatabase()
	if err := db.Where("bid = ?", bid).Delete(&problem.Problem{}).Error; err != nil {
		return err
	}
	return score.DeleteBoothScores(bid)
}

func deleteBooth(c *gin.Context) {
	bid := c.Param("bid")

	if err := removeBoothAll(bid); err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "ok",
	})
}

// deleteBoothUser: 부스와 그 부스 비밀번호까지 지운다(전체 관리자)
func deleteBoothUser(c *gin.Context) {
	bid := c.Param("bid")

	err1 := removeBoothAll(bid)
	err2 := booth.DeletePasswordByBID(bid)
	if err1 != nil || err2 != nil {
		log.Println(err1, err2)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

// makeBoothUser: 부스 비밀번호(부스 코드)를 하나 더 만든다(전체 관리자)
func makeBoothUser(c *gin.Context) {
	type Request struct {
		Password string `json:"password"`
	}

	var req Request
	if err := c.BindJSON(&req); err != nil || strings.TrimSpace(req.Password) == "" {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}

	added, err := booth.AddPasswordIfMissing(strings.TrimSpace(req.Password))
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}
	if !added {
		c.JSON(409, gin.H{"message": "Password exists", "error": "이미 있는 부스 코드입니다."})
		return
	}

	c.JSON(200, gin.H{
		"status": "ok",
	})
}

type addUserReq struct {
	UID string `json:"uid"`
	BID string `json:"bid"`
}

// addUser: 운영자가 QR을 찍어 참여자를 부스 체험자로 추가한다
func addUser(c *gin.Context) {
	var req addUserReq
	if err := c.BindJSON(&req); err != nil || req.UID == "" || req.BID == "" {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}

	already, err := booth.IsUidInBooth(req.BID, req.UID)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}

	if err := booth.AddUidToBooth(req.BID, req.UID); err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "ok",
		"already": already,
	})
}

func setComplexity(c *gin.Context) {
	type Request struct {
		BID        string `json:"bid"`
		Complexity int    `json:"complexity"`
	}

	var req Request
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}

	if err := booth.SetComplexity(req.BID, req.Complexity); err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "ok",
	})
}

type addScoreReq struct {
	UID  string `json:"uid"`
	BID  string `json:"bid"`
	Type string `json:"type"` // qr 또는 view
}

// addBoothScore: QR 확인(100점)·소개 화면 보기(10점) 점수. 점수는 서버가 정하고, 부스마다 방식별로 한 번만 준다.
func addBoothScore(c *gin.Context) {
	var req addScoreReq
	if err := c.BindJSON(&req); err != nil || req.UID == "" || req.BID == "" {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}
	if req.Type == "" {
		req.Type = score.TypeView
	}
	points, ok := score.FixedScore[req.Type]
	if !ok {
		c.JSON(400, gin.H{"error": "알 수 없는 점수 방식입니다."})
		return
	}
	if _, err := booth.GetBooth(req.BID); err != nil {
		c.JSON(404, gin.H{"error": "부스를 찾을 수 없습니다."})
		return
	}
	// QR 점수는 운영자가 체험자로 추가한 경우에만 준다
	if req.Type == score.TypeQR {
		in, err := booth.IsUidInBooth(req.BID, req.UID)
		if err != nil || !in {
			c.JSON(400, gin.H{"error": "아직 부스 체험자로 추가되지 않았습니다."})
			return
		}
	}

	// 확인과 기록을 한 번에(동시에 두 번 와도 한 번만 기록)
	added, err := score.AddOnce(req.BID, req.UID, req.Type, []score.ScoreItem{{PID: "", Score: points}})
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}
	if !added {
		c.JSON(409, gin.H{"error": "이미 점수를 받았습니다."})
		return
	}
	c.JSON(200, gin.H{"success": true, "score": points})
}
