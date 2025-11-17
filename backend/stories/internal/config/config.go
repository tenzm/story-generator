package config

type Config struct {
	HTTPPort        string `env:"HTTP_PORT" envDefault:"8081"`
	DatabaseURL     string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@localhost:5432/lab003?sslmode=disable"`
	OllamaURL       string `env:"OLLAMA_URL" envDefault:"https://openrouter.ai/api/v1"`
	OllamaAPIKey    string `env:"OLLAMA_API_KEY" envDefault:""`
	CharactersURL   string `env:"CHARACTERS_URL" envDefault:"http://localhost:8080"`
	LogLevel        string `env:"LOG_LEVEL" envDefault:"info"`
}
