package booth

import (
	"math/rand"
	"sync"

	"gbl-api/data"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

func GetBooths() ([]Booth, error) {
	db := data.GetDatabase()
	
	var booths []Booth
	err := db.Find(&booths).Error
	return booths, err
}

func GetBooth(bid string) (Booth, error) {
	db := data.GetDatabase()
	
	var booth Booth
	err := db.Where("bid = ?", bid).First(&booth).Error
	return booth, err
}

func GetBoothIdByPassword(password string) (string, error) {
	db := data.GetDatabase()
	var boothPw BoothPassword
	err := db.Where("password = ?", password).First(&boothPw).Error
	if err == gorm.ErrRecordNotFound {
		return "", nil
	} else if err != nil {
		return "", err
	} else {
		return boothPw.BID, nil
	}
}

func DeleteBooth(bid string) error {
	db := data.GetDatabase()
	return db.Delete(&Booth{}, "bid = ?", bid).Error
}

func generateRandomString(n int) string {
	charSet := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = charSet[rand.Intn(len(charSet))]
	}

	return string(b)
}

func generateRandomBID() string {
	return generateRandomString(64)
}

func HasBoothPasswordByBID(bid string) (bool, error) {
	db := data.GetDatabase()
	var count int64
	err := db.Model(&BoothPassword{}).Where("bid = ?", bid).Count(&count).Error
	return count > 0, err
}

// PasswordExists: 같은 부스 비밀번호가 이미 있는가
func PasswordExists(password string) (bool, error) {
	db := data.GetDatabase()
	var count int64
	err := db.Model(&BoothPassword{}).Where("password = ?", password).Count(&count).Error
	return count > 0, err
}

// GetPasswords: 등록된 부스 비밀번호 전체
func GetPasswords() ([]BoothPassword, error) {
	db := data.GetDatabase()
	var list []BoothPassword
	err := db.Order("password asc").Find(&list).Error
	return list, err
}

// AddPasswordIfMissing: 서버를 다시 켤 때마다 같은 비밀번호가 또 생기지 않게 한다
func AddPasswordIfMissing(password string) (bool, error) {
	exists, err := PasswordExists(password)
	if err != nil || exists {
		return false, err
	}
	return true, AddPassword(password)
}

func AddPassword(password string) error {
	db := data.GetDatabase()
	return db.Create(&BoothPassword{
		Password: password,
		BID:      generateRandomBID(),
	}).Error
}

func DeletePasswordByBID(bid string) error {
	db := data.GetDatabase()
	return db.Delete(&BoothPassword{}, "bid = ?", bid).Error
}

// 체험자 목록은 '읽고 → 더하고 → 쓰기'라서, 동시에 여러 명을 추가해도 빠지지 않게 차례로 처리한다
var uidsMu sync.Mutex

func AddUidToBooth(bid string, uid string) error {
	uidsMu.Lock()
	defer uidsMu.Unlock()
	db := data.GetDatabase()
	var booth Booth
	err := db.Where("bid = ?", bid).First(&booth).Error
	if err != nil {
		return err
	}
	for _, u := range booth.UIDs {
		if u == uid {
			return nil // 이미 추가된 참여자
		}
	}
	uids := append(pq.StringArray{}, booth.UIDs...)
	uids = append(uids, uid)
	// 다른 칸(상태·문제 순서)은 건드리지 않고 체험자 목록만 쓴다
	return db.Model(&Booth{}).Where("bid = ?", bid).Update("uids", uids).Error
}

// ClearUsers: 부스 체험자 목록을 비우고 '체험 가능'으로 돌린다
func ClearUsers(bid string) error {
	uidsMu.Lock()
	defer uidsMu.Unlock()
	db := data.GetDatabase()
	return db.Model(&Booth{}).Where("bid = ?", bid).
		Updates(map[string]interface{}{"uids": pq.StringArray{}, "complexity": 0}).Error
}

func SetComplexity(bid string, complexity int) error {
	db := data.GetDatabase()
	res := db.Model(&Booth{}).Where("bid = ?", bid).Update("complexity", complexity)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func IsUidInBooth(bid string, uid string) (bool, error) {
	db := data.GetDatabase()
	var booth Booth
	err := db.Where("bid = ?", bid).First(&booth).Error
	if err != nil {
		return false, err
	}
	for _, u := range booth.UIDs {
		if u == uid {
			return true, nil
		}
	}
	return false, nil
}