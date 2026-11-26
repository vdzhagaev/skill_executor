package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string `yaml:"env" env:"APP_ENV" env-default:"local"`
	DatabaseURL string `env-required:"true" env:"DATABASE_URL"`
	// HTTPServer  HTTPServer `yaml:"http_server"`
	BotToken string `env-required:"true" env:"BOT_TOKEN"`
}

// type HTTPServer struct {
// 	Address           string        `yaml:"address" env-default:"0.0.0.0:8080"`
// 	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout" env:"READ_HEADER_TIMEOUT" env-default:"5s"`
// 	ReadTimeout       time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT" env-default:"5s"`
// 	WriteTimeout      time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT" env-default:"5s"`
// 	IdleTimeout       time.Duration `yaml:"idle_timeout" env-default:"60s"`
// 	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout" env-default:"5s"`
// }

func Load(path string) (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}

	if err := cfg.Valid(); err != nil {
		return nil, fmt.Errorf("invalid config:\n%w", err)
	}
	return &cfg, nil
}

func (c Config) Valid() error {
	// TODO: implement validation logic
	return nil
}
