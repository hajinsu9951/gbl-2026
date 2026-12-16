package config

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"gbl-api/config"

	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var app *firebase.App

// SetupFirebase: serviceAccountKey.json 이 없으면 푸시 알림만 건너뛴다(서버는 멈추지 않음)
func SetupFirebase() {
	serviceAccountKeyFilePath, err := filepath.Abs(config.ServiceAccountKeyFilePath)
	if err != nil {
		log.Println("firebase: key path error:", err)
		return
	}
	if _, err := os.Stat(serviceAccountKeyFilePath); err != nil {
		log.Println("firebase: serviceAccountKey.json 없음 - 푸시 알림을 보내지 않습니다")
		return
	}

	opt := option.WithCredentialsFile(serviceAccountKeyFilePath)

	app, err = firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Println("firebase load error:", err)
		app = nil
	}
}

// GetFirebaseApp: 설정이 없으면 nil
func GetFirebaseApp() *firebase.App {
	if app == nil {
		SetupFirebase()
	}
	return app
}
