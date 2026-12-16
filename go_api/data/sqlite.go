package data

import (
	"gbl-api/config"

	// C 컴파일러 없이 윈도 노트북에서도 돌도록 순수 Go SQLite 드라이버를 쓴다(gorm 사용법은 같음)
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// 여러 화면이 몇 초마다 동시에 읽어 가도 '데이터베이스 잠김'이 나지 않게 하는 설정
//   - WAL: 쓰는 동안에도 읽기가 기다리지 않음
//   - synchronous NORMAL: 디스크가 느린 노트북에서도 쓰기가 빠름
//   - busy_timeout: 잠깐 겹치면 오류 대신 기다림(10초)
const sqlitePragmas = "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(10000)"

func getSqliteDatabase() *gorm.DB {
	dsn := config.SqliteFilename + sqlitePragmas
	if config.SqliteMemory {
		dsn = "file::memory:?cache=shared"
	}
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	// 연결 하나로 차례차례 처리한다(한 강의실 규모에서는 충분하고, 잠김이 생기지 않음)
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	return db
}
