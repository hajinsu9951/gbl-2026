package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"gbl-api/config"
	"gbl-api/controllers/booth"
	"gbl-api/controllers/notification"
	"gbl-api/controllers/problem"
	"gbl-api/controllers/score"
	"gbl-api/controllers/user"
	"gbl-api/data"
	"gbl-api/migrations"
	"gbl-api/server"

	"github.com/gin-gonic/gin"
)

// 기본 부스 비밀번호(부스 코드). booth_passwords.txt 가 있으면 그 파일을 쓴다.
var defaultPasswords = []string{
	"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8",
	"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9", "M10", "M11", "M12",
	"ME1", "ME2", "ME3", "ME4", "ME5", "ME6",
	"S1", "S2", "S3", "S4", "S5", "S6", "S7", "S8", "S9", "S10", "S11", "S12", "S13", "S14",
	"Test",
}

func main() {
	if config.DebugMode {
		fmt.Println("DEBUG_MODE is enabled.")
		gin.SetMode(gin.DebugMode)
	} else {
		fmt.Println("DEBUG_MODE is disabled.")
		gin.SetMode(gin.ReleaseMode)
	}

	_ = os.MkdirAll("logs", 0o755)
	stamp := time.Now().Format("2006-01-02-15-04-05")
	serverLog, err := os.Create(fmt.Sprintf("logs/server-%s.log", stamp))
	if err != nil {
		panic(err)
	}
	defer serverLog.Close()
	gin.DefaultWriter = serverLog

	errorLog, err := os.Create(fmt.Sprintf("logs/error-%s.log", stamp))
	if err != nil {
		panic(err)
	}
	defer errorLog.Close()
	// 오류는 파일과 화면에 함께 남긴다
	gin.DefaultErrorWriter = io.MultiWriter(errorLog, os.Stderr)
	log.SetOutput(io.MultiWriter(errorLog, os.Stderr))

	if config.Getenv("MASTER_PASSWORD") == "" {
		fmt.Println("[주의] MASTER_PASSWORD 가 없습니다. go_api/.env 에 MASTER_PASSWORD=... 를 적어야 전체 관리자 기능을 쓸 수 있습니다.")
	}

	db := data.GetDatabase()
	db.AutoMigrate(&booth.Booth{})
	db.AutoMigrate(&booth.BoothPassword{})
	db.AutoMigrate(&user.User{})
	db.AutoMigrate(&problem.Problem{})
	db.AutoMigrate(&notification.Notification{})
	db.AutoMigrate(&score.Participation{}) // 점수 장부(QR·소개 화면·문제 점수 모두)
	migrations.MigrateMaster(db)
	migrations.MigrateBoothScoreHistory() // 예전 표(지금은 쓰지 않음)
	score.UpdateLastScoreChanged()

	passwords := defaultPasswords
	if lines, err := config.ReadLines(config.BoothPasswordFile); err == nil && len(lines) > 0 {
		passwords = lines
		fmt.Printf("부스 코드 %d개를 %s 에서 읽었습니다\n", len(lines), config.BoothPasswordFile)
	}

	// 없는 부스 코드만 새로 만든다(다시 켤 때 같은 코드가 또 생기지 않게)
	added := 0
	for _, password := range passwords {
		ok, err := booth.AddPasswordIfMissing(password)
		if err != nil {
			log.Printf("Failed to add password %s: %v", password, err)
		} else if ok {
			added++
		}
	}
	fmt.Printf("부스 코드: 새로 %d개, 모두 %d개\n", added, len(passwords))

	r := server.CreateRouter()
	fmt.Printf("GBL API: http://%s:%s\n", config.Hostname, config.Port)
	r.Run(config.Hostname + ":" + config.Port)
}
