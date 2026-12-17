package models

// возможные статусы работы над заданием
const (
	StatusUnresolved = "unresolved"
	StatusResolved   = "resolved"
	StatusRepeat     = "repeat"
)

// SavedTask - личная карточка задания студента
type SavedTask struct {
	ID            int64
	StudentID     int64
	TaskID        int64
	Note          string
	Status        string
	ViewedVersion int32
	LatestVersion int32
}

// HasNewExplanation проверяет появился ли непросмотренный разбор
func (task SavedTask) HasNewExplanation() bool {
	return task.LatestVersion > task.ViewedVersion
}

// Explanation - опубликованная версия учебного разбора
type Explanation struct {
	TaskID  int64  `json:"task_id"`
	Text    string `json:"text"`
	Version int32  `json:"version"`
}

// ExplanationChanged - событие публикации разбора в kafka
type ExplanationChanged struct {
	EventID string `json:"event_id"`
	TaskID  int64  `json:"task_id"`
	Version int32  `json:"version"`
}
