package config

const Addr = ":8080"

type Config struct {
	Addr string
}

func Load() *Config {

	return &Config{Addr: Addr}
}
