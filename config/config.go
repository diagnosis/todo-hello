package config

const Addr = ":8080"
const DBURL = "postgresql://postgres:postgres@localhost:5432/todo_hello"

type Config struct {
	Addr        string
	DatabaseURL string
}

func Load() *Config {

	return &Config{Addr: Addr, DatabaseURL: DBURL}
}
