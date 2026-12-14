package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"tasks/internal/domain"
)

type taskModel struct {
	ID          int64  `db:"id"`
	OwnerID     int64  `db:"owner_id"`
	Title       string `db:"title"`
	Description string `db:"description"`
}

func (m *taskModel) toDomain() *domain.Task {
	return &domain.Task{
		ID:          m.ID,
		OwnerID:     m.OwnerID,
		Title:       m.Title,
		Description: m.Description,
	}
}

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrTaskNotFound
	}

	return fmt.Errorf("%w: %v", domain.ErrInternal, err)
}
