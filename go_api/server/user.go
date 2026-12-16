package server

import (
	"log"
	"sort"
	"strings"
	"time"

	"gbl-api/controllers/booth"
	"gbl-api/controllers/score"
	"gbl-api/controllers/user"
	"gbl-api/data"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func authLogin(c *gin.Context) {
	var u user.User
	err := c.BindJSON(&u)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}

	if user.IsUserExist(u.UID) {
		u = user.GetUser(u.UID)
		c.JSON(200, gin.H{
			"message": "Login success",
			"type":    u.Type,
			"name":    u.Name,
		})
	} else {
		c.JSON(404, gin.H{
			"message": "User not found",
		})
	}
}

func authRegister(c *gin.Context) {
	var u user.User
	err := c.BindJSON(&u)
	if err != nil || strings.TrimSpace(u.UID) == "" {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}
	if strings.TrimSpace(u.Name) == "" {
		u.Name = "이름 없음"
	}

	err = user.RegisterUser(u)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "Register success",
	})
}

type historyType struct {
	Name    string `json:"name"`
	Score   int    `json:"score"`
	QR      int    `json:"qr"`
	View    int    `json:"view"`
	Problem int    `json:"problem"`
}

// userInfo: 내 총점·등수·부스별 점수(참여한 순서대로)
func userInfo(c *gin.Context) {
	uid := c.Param("uid")
	totalScore, _ := score.GetTotalScore(uid)
	rank, _ := score.GetRank(uid)

	rows, err := score.GetUserRows(uid)
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	}

	history := []historyType{}
	index := map[string]int{}
	for _, r := range rows {
		i, ok := index[r.BID]
		if !ok {
			name := "(지워진 부스)"
			if b, err := booth.GetBooth(r.BID); err == nil {
				name = b.Name
			}
			history = append(history, historyType{Name: name})
			i = len(history) - 1
			index[r.BID] = i
		}
		h := &history[i]
		h.Score += r.Score
		switch r.Type {
		case score.TypeQR:
			h.QR += r.Score
		case score.TypeView:
			h.View += r.Score
		default:
			h.Problem += r.Score
		}
	}

	c.JSON(200, gin.H{
		"total_score": totalScore,
		"now_rank":    rank,
		"history":     history,
		"time":        time.Now().Format("2006-01-02 15:04:05"),
	})
}

// userList: 가입한 참여자 목록(운영자가 카메라 없이 이름으로 추가할 때)
func userList(c *gin.Context) {
	db := data.GetDatabase()
	var users []user.User
	if err := db.Find(&users).Error; err != nil {
		log.Println(err)
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}
	type item struct {
		UID  string `json:"uid"`
		Name string `json:"name"`
		Type string `json:"type"`
	}
	out := make([]item, 0, len(users))
	for _, u := range users {
		out = append(out, item{UID: u.UID, Name: u.Name, Type: u.Type})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	c.JSON(200, gin.H{"users": out})
}

func authBoothAdmin(c *gin.Context) {
	var boothPw booth.BoothPassword
	err := c.BindJSON(&boothPw)
	if err != nil || strings.TrimSpace(boothPw.Password) == "" {
		c.JSON(400, gin.H{
			"message": "Invalid request",
		})
		return
	}

	bid, err := booth.GetBoothIdByPassword(strings.TrimSpace(boothPw.Password))
	if err != nil {
		log.Println(err)
		c.JSON(500, gin.H{
			"message": "Internal server error",
		})
		return
	} else if bid == "" {
		c.JSON(404, gin.H{
			"message": "Booth not found",
		})
		return
	}

	_, err = booth.GetBooth(bid)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(200, gin.H{
				"bid":        bid,
				"is_created": false,
			})
		} else {
			log.Println(err)
			c.JSON(500, gin.H{
				"message": "Internal server error",
			})
		}
	} else {
		c.JSON(200, gin.H{
			"bid":        bid,
			"is_created": true,
		})
	}
}
