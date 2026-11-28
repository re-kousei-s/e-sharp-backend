package config

import "os"

type Config struct {
	Addr string
}

func port() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "1323"
	}

	return port
}

func Load() (*Config, error) {
	return &Config{
		Addr: ":" + port(),
	}, nil // 現状nilを返しているが、将来値とその検証が増えた場合は、構造体インスタンス生成前にiferrして早期リターンする。
}
