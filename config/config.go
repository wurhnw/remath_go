package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// config содержит настройки одного микросервиса
type Config struct {
	HTTPAddr         string `yaml:"http_addr"`
	GRPCAddr         string `yaml:"grpc_addr"`
	DatabaseURL      string `yaml:"database_url"`
	ExplanationsAddr string `yaml:"explanations_addr"`
	RedisAddr        string `yaml:"redis_addr"`
	KafkaAddr        string `yaml:"kafka_addr"`
	KafkaTopic       string `yaml:"kafka_topic"`
}

// Load загружает настройки сервиса по его названию
func Load(name string) (Config, error) {
	data, err := os.ReadFile("config.docker.yaml")
	if err != nil {
		return Config{}, err
	}

	// ключ - название сервиса, значение - его настройки
	var services map[string]Config

	if err := yaml.Unmarshal(data, &services); err != nil {
		return Config{}, err
	}

	cfg, ok := services[name]
	if !ok {
		return Config{}, fmt.Errorf("нет настроек для %s", name)
	}

	return cfg, nil
}
