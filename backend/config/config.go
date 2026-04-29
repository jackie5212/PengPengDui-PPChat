package config

import (
	"os"
	"strconv"
)

type Config struct {
	ListenAddr string
	MySQLDSN   string

	// 用于前端当前“未登录态”的联调：如果没有提供 X-User-Id/ userId，则用 demo 用户兜底
	DemoMode  bool
	DemoUserID uint64
}

func Load() Config {
	listenAddr := getenv("LISTEN_ADDR", ":8080")
	mysqlDSN := os.Getenv("MYSQL_DSN")
	if mysqlDSN == "" {
		// 给出一个默认值，便于你本地启动时快速修改
		// 注意：你需要替换为自己的云数据库连接串
		mysqlDSN = "root:password@tcp(127.0.0.1:3306)/xq?parseTime=true&charset=utf8mb4&loc=Local"
	}

	demoMode := getenvBool("DEMO_MODE", "true")
	demoUserID := getenvUint64("DEMO_USER_ID", 1)

	return Config{
		ListenAddr: listenAddr,
		MySQLDSN:   mysqlDSN,
		DemoMode:   demoMode,
		DemoUserID: demoUserID,
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvBool(key, def string) bool {
	if v := os.Getenv(key); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			return b
		}
	}
	b, _ := strconv.ParseBool(def)
	return b
}

func getenvUint64(key string, def uint64) uint64 {
	if v := os.Getenv(key); v != "" {
		u, err := strconv.ParseUint(v, 10, 64)
		if err == nil {
			return u
		}
	}
	return def
}

