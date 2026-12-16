package config

import (
	"bufio"
	"os"
	"strings"
)

const (
	// 화면 서버(Next)가 127.0.0.1:8080 으로 넘겨 주므로 같은 주소로 연다(윈도에서 localhost 는 IPv6 로 열릴 수 있음)
	Hostname = "127.0.0.1"
	Port     = "8080"
)

// 부스 비밀번호(부스 코드) 목록 파일. 한 줄에 하나. 없으면 서버에 적힌 기본 목록을 쓴다.
const BoothPasswordFile = "booth_passwords.txt"

// 비밀 설정 파일(저장소에 올리지 않음). MASTER_PASSWORD=... 꼴로 적는다.
const SecretEnvFile = ".env"

// Getenv: 환경 변수 → go_api/.env → ../ts_fe/.env 순서로 찾는다
// (화면 쪽 .env 의 MASTER_PASSWORD 를 그대로 쓰면 비밀번호를 한 곳에서만 관리할 수 있다)
func Getenv(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	for _, path := range []string{SecretEnvFile, "../ts_fe/.env.local", "../ts_fe/.env"} {
		if v := readEnvFile(path, key); v != "" {
			return v
		}
	}
	return ""
}

func readEnvFile(path, key string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == key {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

// ReadLines: 빈 줄과 # 줄을 뺀 줄 목록
func ReadLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, sc.Err()
}
