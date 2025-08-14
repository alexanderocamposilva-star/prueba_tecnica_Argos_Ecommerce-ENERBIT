package config

type Config struct {
	DatabaseURL string
	GRPCPort    string
}

func LoadConfig() *Config {
	return &Config{
		DatabaseURL: "postgres://aosilva:9625245@localhost:5432/bdtest?sslmode=disable",
		GRPCPort:    ":50051", // Puerto por defecto para gRPC
	}
}
