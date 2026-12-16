package firebase

import (
	"context"
	"log"

	"firebase.google.com/go/messaging"
	fbConfig "gbl-api/api/firebase/config"
	"gbl-api/config"
)

// SendNotification: 푸시 알림. Firebase 설정이나 받을 기기 토큰이 없으면 보내지 않고 넘어간다.
// (공지 자체는 데이터베이스에 저장되어 참여자 '공지' 화면에 나온다)
func SendNotification(title, body string) {
	if config.RegistriationToken == "" {
		return
	}
	app := fbConfig.GetFirebaseApp()
	if app == nil {
		return
	}

	ctx := context.Background()
	client, err := app.Messaging(ctx)
	if err != nil {
		log.Printf("error getting Messaging client: %v\n", err)
		return
	}

	message := &messaging.Message{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Token: config.RegistriationToken,
	}

	response, err := client.Send(ctx, message)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println("Successfully sent message:", response)
}
