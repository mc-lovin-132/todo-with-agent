package repository

import (
	"context"

	"github.com/jmoiron/sqlx"

	"tasks/internal/domain"
)

type taskRepository interface {
	Create(ctx context.Context, ownerID int64, title, description string) (int64, error)
	List(ctx context.Context, ownerID *int64) ([]*domain.Task, error)
	Delete(ctx context.Context, id int64) error
	Update(ctx context.Context, id int64, title, description *string) (int64, error)
	GetById(ctx context.Context, id int64) (*domain.Task, error)
}

type TaskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

var _ taskRepository = (*TaskRepository)(nil)

func (r *TaskRepository) Create(ctx context.Context, ownerID int64, title, description string) (int64, error) {
	var id int64
	if err := r.db.GetContext(ctx, &id, createTaskQuery, ownerID, title, description); err != nil {
		return 0, mapDBError(err)
	}

	return id, nil
}

func (r *TaskRepository) List(ctx context.Context, ownerID *int64) ([]*domain.Task, error) {
	query := listTasksQuery

	var args []any
	if ownerID != nil {
		query = listTasksByOwnerQuery
		args = append(args, *ownerID)
	}

	var models []taskModel
	if err := r.db.SelectContext(ctx, &models, query, args...); err != nil {
		return nil, mapDBError(err)
	}

	tasks := make([]*domain.Task, 0, len(models))
	for i := range models {
		tasks = append(tasks, models[i].toDomain())
	}

	return tasks, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, deleteTaskQuery, id)
	if err != nil {
		return mapDBError(err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return mapDBError(err)
	}
	if affected == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *TaskRepository) Update(ctx context.Context, id int64, title, description *string) (int64, error) {
	var updatedID int64
	if err := r.db.GetContext(ctx, &updatedID, updateTaskQuery, id, title, description); err != nil {
		return 0, mapDBError(err)
	}

	return updatedID, nil
}

func (r *TaskRepository) GetById(ctx context.Context, id int64) (*domain.Task, error) {
	var model taskModel
	if err := r.db.GetContext(ctx, &model, getTaskByIDQuery, id); err != nil {
		return nil, mapDBError(err)
	}

	return model.toDomain(), nil
}
