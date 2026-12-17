package models

import "testing"

func TestHasNewExplanation(t *testing.T) {
	tests := []struct {
		name   string
		latest int32
		viewed int32
		want   bool
	}{
		{"Разбора ещё нет", 0, 0, false},
		{"Первый разбор", 1, 0, true},
		{"Разбор просмотрен", 1, 1, false},
		{"Разбор обновлён", 2, 1, true},
		{"Новая версия просмотрена", 2, 2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := SavedTask{
				LatestVersion: tt.latest,
				ViewedVersion: tt.viewed,
			}

			got := task.HasNewExplanation()

			if got != tt.want {
				t.Errorf("получили %v, ожидали %v", got, tt.want)
			}
		})
	}
}
