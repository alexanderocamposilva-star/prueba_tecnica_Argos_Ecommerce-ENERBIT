package config

type Config struct {
	DatabaseURL string
	HTTPPort    string
}

func LoadConfig() *Config {
	return &Config{
		DatabaseURL: "postgres://aosilva:9625245@localhost:5432/bdtest?sslmode=disable",
		HTTPPort:    ":8080", // Puerto por defecto para HTTP REST
	}
}
