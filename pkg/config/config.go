package config

const Addr = ":8080"
const DBURL = "postgresql://postgres:postgres@localhost:5432/todo_hello"
const DBURL_DEV = "postgresql://postgres:postgres@localhost:5432/todo_hello_dev?sslmode=disable"
const DBURL_TEST = "postgresql://postgres:postgres@localhost:5432/todo_hello_test?sslmode=disable"

type Config struct {
	Addr        string
	DatabaseURL string
}

func Load(mode string) *Config {
	switch mode {
	case "test":
		return &Config{Addr: Addr, DatabaseURL: DBURL_TEST}
	case "dev":
		return &Config{Addr: Addr, DatabaseURL: DBURL_DEV}
	default:
		return &Config{Addr: Addr, DatabaseURL: DBURL}
	}
}
