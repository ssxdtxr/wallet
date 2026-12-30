package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	DatabaseURL string `yaml:"database_url" env:"DATABASE_URL" env-required:"true"`
	Port        string `yaml:"port" env:"PORT" env-default:"8080"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	if err := cleanenv.ReadConfig("config.yml", cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
