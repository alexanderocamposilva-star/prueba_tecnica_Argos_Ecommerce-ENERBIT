package config

type Config struct {
	DatabaseURL        string
	HTTPPort           string
	UserServiceGRPCHost  string
	ProductServiceHTTPHost string
}

func LoadConfig() *Config {
	return &Config{
		DatabaseURL:        "postgres://aosilva:9625245@localhost:5432/bdtest?sslmode=disable",
		HTTPPort:           ":8081", // Puerto por defecto para HTTP REST del Order Service
		UserServiceGRPCHost:  "localhost:50051",
		ProductServiceHTTPHost: "http://localhost:8080",
	}
}
