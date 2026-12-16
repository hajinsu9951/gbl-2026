package server

import (
	"net/http"
	"path/filepath"
	"strings"

	"gbl-api/controllers/master"
	"gbl-api/data"

	"github.com/gin-gonic/gin"
)

// DB 미들웨어 추가
func DBMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		db := data.GetDatabase()
		c.Set("db", db)
		c.Next()
	}
}

// serveUpload: 올린 파일만 내보낸다. .env 같은 숨김 파일과 폴더 밖 경로는 막는다.
func serveUpload(c *gin.Context) {
	name := strings.TrimPrefix(c.Param("filepath"), "/")
	base := filepath.Base(name)
	if name == "" || base != name || strings.HasPrefix(base, ".") {
		c.Status(http.StatusNotFound)
		return
	}
	c.File(filepath.Join("upload", base))
}

func CreateRouter() *gin.Engine {
	r := gin.Default()

	// 전역 미들웨어로 DB 설정
	r.Use(DBMiddleware())

	r.GET("/getfile/*filepath", serveUpload)
	r.HEAD("/getfile/*filepath", serveUpload)

	api := r.Group("/api")
	{
		api.POST("/upload/", uploadFile)

		// 전체 관리자만: 부스 코드 만들기·지우기
		api.DELETE("/boothuser/:bid/", MasterAuth(), deleteBoothUser)
		api.POST("/makeboothuser/", MasterAuth(), makeBoothUser)

		masterGroup := api.Group("/master")
		{
			masterGroup.GET("/", master.GetMasterInfo)
			masterGroup.POST("/", MasterAuth(), master.UpdateMasterInfo)
		}

		admin := api.Group("/admin", MasterAuth())
		{
			admin.POST("/check/", masterCheck)
			admin.GET("/booths/", adminBooths)
			admin.GET("/scores/", adminScores)
			admin.POST("/reset/", adminResetScores)
			admin.GET("/problems/:bid/", adminProblems)
		}

		auth := api.Group("/auth")
		{
			auth.POST("/login/", authLogin)
			auth.POST("/register/", authRegister)
			auth.POST("/boothadmin/", authBoothAdmin)
		}

		booth := api.Group("/booth")
		{
			booth.GET("/", getBooths)
			booth.GET("/:bid/", getBooth)
			booth.DELETE("/:bid/", MasterAuth(), deleteBooth)
			booth.POST("/check/", checkBooth)

			booth.POST("/make/", makeBooth)

			booth.POST("/adduser/", addUser)

			booth.PATCH("/complexity/", setComplexity)

			// 부스별 점수 지급(중복 지급 방지)
			booth.POST("/addscore/", addBoothScore)
		}

		problem := api.Group("/problem")
		{
			problem.GET("/:bid/", problemList)

			problem.POST("/make/:bid/", problemMake)
			problem.POST("/submit/:bid/", problemSubmit)
		}

		ranking := api.Group("/ranking")
		{
			ranking.GET("/", rankingList)
		}

		user := api.Group("/user")
		{
			user.GET("/:uid/", userInfo)
			// 화면에서 부르던 주소. 부스 점수 지급과 같은 처리를 한다.
			user.POST("/addscore/", addBoothScore)
		}

		api.GET("/users/", userList)

		notification := api.Group("/notification")
		{
			notification.GET("/", notificationList)

			notification.POST("/make/", MasterAuth(), notificationMake)
		}
	}

	return r
}
