package config

type Config struct {
	HTTPPort     string `env:"HTTP_PORT" envDefault:"8080"`
	DatabaseURL  string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@localhost:5432/lab003?sslmode=disable"`
	LogLevel     string `env:"LOG_LEVEL" envDefault:"info"`
}
