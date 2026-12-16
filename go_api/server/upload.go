package server

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func generateRandomString(length int) string {
	rnd := make([]byte, length)
	rand.Read(rnd)
	return base64.URLEncoding.EncodeToString(rnd)
}

func generateRandomFilePath(ext string) string {
	rnd := generateRandomString(32)
	return rnd + "." + ext
}

// 올릴 수 있는 파일 종류
var allowedExt = map[string]bool{
	"jpg": true, "jpeg": true, "png": true, "gif": true, "webp": true,
	"pdf": true, "mp4": true, "mov": true, "webm": true, "m4v": true,
}

func uploadFile(c *gin.Context) {
	f, err := c.FormFile("file")
	if err != nil || f == nil {
		c.JSON(400, gin.H{"error": "파일이 없습니다."})
		return
	}
	if f.Size > 1024*1024*500 {
		c.JSON(400, gin.H{
			"error": "file size too big",
		})
		return
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.Filename), "."))
	if ext == "" {
		// 화면에서 Blob으로 보내면 이름이 'blob'이라 확장자가 없다. 내용 종류로 정한다.
		switch ct := f.Header.Get("Content-Type"); {
		case strings.Contains(ct, "pdf"):
			ext = "pdf"
		case strings.Contains(ct, "png"):
			ext = "png"
		case strings.Contains(ct, "jpeg"), strings.Contains(ct, "jpg"):
			ext = "jpg"
		case strings.Contains(ct, "mp4"):
			ext = "mp4"
		case strings.Contains(ct, "quicktime"):
			ext = "mov"
		}
	}
	if !allowedExt[ext] {
		c.JSON(400, gin.H{"error": "올릴 수 없는 파일 종류입니다. (그림, PDF, 동영상)"})
		return
	}

	_ = os.MkdirAll("upload", 0o755)
	generatedFileName := generateRandomFilePath(ext)
	if err := c.SaveUploadedFile(f, filepath.Join("upload", generatedFileName)); err != nil {
		c.JSON(500, gin.H{"error": "파일을 저장하지 못했습니다."})
		return
	}
	c.JSON(200, gin.H{
		"success": true,
		"file":    generatedFileName,
	})
}
