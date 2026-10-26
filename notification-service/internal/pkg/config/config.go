package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type DBConfig struct {
	Name         string   `env:"DB_NAME,required"`
	User         string   `env:"DB_USER,required"`
	PasswordFile string   `env:"DB_PASSWORD_FILE,required"`
	Host         string   `env:"DB_HOST,required"`
	Port         int      `env:"DB_PORT,required"`
	Options      []string `env:"DB_OPTIONS"`
}

type KafkaConfig struct {
	Brokers        []string `env:"KAFKA_BROKERS,required"`
	Topics         []string `env:"KAFKA_TOPICS,required"`
	ConsumerGroup  string   `env:"KAFKA_CONSUMER_GROUP,required"`
	MaxPollRecords int      `env:"KAFKA_MAX_POLL_RECORDS,required"`
}

type ResendConfig struct {
	APIKeyFile string `env:"RESEND_API_KEY_FILE,required"`
	From       string `env:"RESEND_FROM,required"`
}

type Config struct {
	DB                DBConfig
	Kafka             KafkaConfig
	Resend            ResendConfig
	FileSenderDir     string `env:"FILE_SENDER_DIR" envDefault:"filesender"`
	TelegramTokenFile string `env:"TELEGRAM_TOKEN_FILE,required"`
}

func ReadConfig() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		var z Config
		return z, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}
