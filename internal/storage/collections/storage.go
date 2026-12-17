package collections

import (
	"context"
	"errors"

	"remath/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	DB *pgxpool.Pool
}

// создаем таблицы при запуске сервиса
func (s Storage) Init(ctx context.Context) error {
	_, err := s.DB.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS saved_tasks (
            id BIGSERIAL PRIMARY KEY,
            student_id BIGINT NOT NULL,
            task_id BIGINT NOT NULL,
            note TEXT NOT NULL DEFAULT '',
            status TEXT NOT NULL DEFAULT 'unresolved',
            viewed_version INTEGER NOT NULL DEFAULT 0,
            UNIQUE(student_id, task_id)
        );

        CREATE TABLE IF NOT EXISTS explanation_versions (
            task_id BIGINT PRIMARY KEY,
            version INTEGER NOT NULL
        );
    `)

	return err
}

// сохраняем задание, если его еще нет в подборке
func (s Storage) Save(
	ctx context.Context,
	student, task int64,
) (bool, error) {

	tag, err := s.DB.Exec(ctx, `
        INSERT INTO saved_tasks (student_id, task_id)
        VALUES ($1, $2)
        ON CONFLICT (student_id, task_id) DO NOTHING
    `, student, task)

	return tag.RowsAffected() == 1, err
}

// получаем карточки вместе с последними версиями разборов
const selectCards = `
    SELECT
        s.id,
        s.student_id,
        s.task_id,
        s.note,
        s.status,
        s.viewed_version,
        COALESCE(v.version, 0)
    FROM saved_tasks s
    LEFT JOIN explanation_versions v
        ON v.task_id = s.task_id
    WHERE s.student_id = $1
`

// переносим данные из строки PostgreSQL в модель карточки
func scan(row pgx.Row) (models.SavedTask, error) {
	var card models.SavedTask

	err := row.Scan(
		&card.ID,
		&card.StudentID,
		&card.TaskID,
		&card.Note,
		&card.Status,
		&card.ViewedVersion,
		&card.LatestVersion,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		err = models.ErrNotFound
	}

	return card, err
}

// получение одной карточки
func (s Storage) Get(
	ctx context.Context,
	student, task int64,
) (models.SavedTask, error) {

	row := s.DB.QueryRow(ctx,
		selectCards+" AND s.task_id = $2",
		student, task,
	)

	return scan(row)
}

// получение всей подборки студента
func (s Storage) List(
	ctx context.Context,
	student int64,
) ([]models.SavedTask, error) {

	rows, err := s.DB.Query(ctx,
		selectCards+" ORDER BY s.id DESC",
		student,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var cards []models.SavedTask

	for rows.Next() {
		card, err := scan(rows)

		if err != nil {
			return nil, err
		}

		cards = append(cards, card)
	}

	return cards, rows.Err()
}

// проверяем, что изменяемая карточка существует
func (s Storage) change(
	ctx context.Context,
	query string,
	args ...any,
) error {

	tag, err := s.DB.Exec(ctx, query, args...)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}

	return nil
}

// редактирование заметки и статуса
func (s Storage) Edit(
	ctx context.Context,
	student, task int64,
	note, status *string,
) error {

	return s.change(ctx, `
        UPDATE saved_tasks
        SET note = COALESCE($3, note),
            status = COALESCE($4, status)
        WHERE student_id = $1 AND task_id = $2
    `, student, task, note, status)
}

// удаление карточки
func (s Storage) Delete(
	ctx context.Context,
	student, task int64,
) error {

	return s.change(ctx, `
        DELETE FROM saved_tasks
        WHERE student_id = $1 AND task_id = $2
    `, student, task)
}

// сохранение просмотренной версии
// отмечаем версию, которую студент успешно открыл
func (s Storage) MarkViewed(
	ctx context.Context,
	id int64,
	version int32,
) error {

	return s.change(ctx, `
        UPDATE saved_tasks
        SET viewed_version = GREATEST(viewed_version, $2)
        WHERE id = $1
    `, id, version)
}

// сохраняем последнюю известную версию разбора из Kafka
func (s Storage) Apply(
	ctx context.Context,
	event models.ExplanationChanged,
) error {

	_, err := s.DB.Exec(ctx, `
        INSERT INTO explanation_versions (task_id, version)
        VALUES ($1, $2)
        ON CONFLICT (task_id) DO UPDATE
        SET version = GREATEST(
            explanation_versions.version,
            EXCLUDED.version
        )
    `, event.TaskID, event.Version)

	return err
}
