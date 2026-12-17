package config

import (
	"os"
	"testing"
)

// проверяем чтение настроек обоих сервисов
func TestLoad(t *testing.T) {
	// переходим из папки config в корень проекта
	t.Chdir("..")

	for _, name := range []string{"collections", "explanations"} {
		cfg, err := Load(name)

		if err != nil {
			t.Fatal(err)
		}

		if cfg.KafkaTopic != "explanations.changed.v1" {
			t.Errorf("Неверный топик сервиса %s", name)
		}

		if cfg.DatabaseURL == "" {
			t.Errorf("Не указана база данных сервиса %s", name)
		}
	}

	// проверяем запрос несуществующего сервиса
	_, err := Load("unknown")
	if err == nil {
		t.Error("Ожидалась ошибка для неизвестного сервиса")
	}
}

// проверяем ошибки чтения конфигурации
func TestLoadErrors(t *testing.T) {
	// создаем временную пустую папку
	t.Chdir(t.TempDir())

	_, err := Load("collections")
	if err == nil {
		t.Error("Ожидалась ошибка отсутствия файла")
	}

	// создаем файл с некорректным yaml
	err = os.WriteFile("config.docker.yaml", []byte("["), 0600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Load("collections")
	if err == nil {
		t.Error("Ожидалась ошибка разбора YAML")
	}
}
