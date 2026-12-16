package server

import (
	"sort"

	"gbl-api/controllers/score"
	"gbl-api/controllers/user"

	"github.com/gin-gonic/gin"
)

type rankType struct {
	Rank          int    `json:"rank"`
	Name          string `json:"name"`
	Score         int    `json:"score"`
	LastBoothName string `json:"last_booth_name"`
}

// rankingList: 점수 높은 순. 동점은 같은 등수. 이름을 못 찾는 참여자가 있어도 목록 전체가 멈추지 않게 한다.
func rankingList(c *gin.Context) {
	ranks := []rankType{}
	scores := score.GetScores()
	rankOf := score.GetRanks()
	for uid, s := range scores {
		name, err := user.GetNameFromUID(uid)
		if err != nil || name == "" {
			name = "(이름 없음)"
		}
		lastBooth, _ := user.GetLastBoothFromUID(uid)

		ranks = append(ranks, rankType{
			Rank:          rankOf[uid],
			Name:          name,
			Score:         s,
			LastBoothName: lastBooth,
		})
	}

	sort.SliceStable(ranks, func(i, j int) bool {
		if ranks[i].Score != ranks[j].Score {
			return ranks[i].Score > ranks[j].Score
		}
		return ranks[i].Name < ranks[j].Name
	})

	c.JSON(200, gin.H{
		"ranks": ranks,
	})
}
