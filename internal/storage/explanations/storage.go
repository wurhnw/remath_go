package explanations

import (
	"context"
	"errors"

	"remath/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Storage отвечает за работу с базой учебных разборов
type Storage struct {
	DB *pgxpool.Pool
}

// создаем таблицу при запуске сервиса
func (s Storage) Init(ctx context.Context) error {
	_, err := s.DB.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS explanations (
            task_id BIGINT NOT NULL,
            version INTEGER NOT NULL,
            text TEXT NOT NULL,
            created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
            sent BOOLEAN NOT NULL DEFAULT false,
            PRIMARY KEY (task_id, version)
        );

        ALTER TABLE explanations
        ADD COLUMN IF NOT EXISTS sent BOOLEAN NOT NULL DEFAULT false;
    `)

	return err
}

// получаем последнюю опубликованную версию разбора
func (s Storage) Latest(ctx context.Context, id int64) (models.Explanation, error) {
	var e models.Explanation

	err := s.DB.QueryRow(ctx, `
        SELECT task_id, text, version
        FROM explanations
        WHERE task_id = $1
        ORDER BY version DESC
        LIMIT 1
    `, id).Scan(&e.TaskID, &e.Text, &e.Version)

	if errors.Is(err, pgx.ErrNoRows) {
		return e, models.ErrNotFound
	}

	return e, err
}

// сохраняем новую версию, не удаляя предыдущие
func (s Storage) Insert(ctx context.Context, e models.Explanation) error {
	result, err := s.DB.Exec(ctx, `
        INSERT INTO explanations (task_id, text, version)
        VALUES ($1, $2, $3)
        ON CONFLICT DO NOTHING
    `, e.TaskID, e.Text, e.Version)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return models.ErrConflict
	}

	return nil
}
