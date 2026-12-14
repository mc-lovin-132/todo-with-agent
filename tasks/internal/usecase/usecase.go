package usecase

import (
	"context"
	"unicode/utf8"

	"tasks/internal/domain"
)

type taskRepository interface {
	Create(ctx context.Context, ownerID int64, title, description string) (int64, error)
	List(ctx context.Context, ownerID *int64) ([]*domain.Task, error)
	Delete(ctx context.Context, id int64) error
	Update(ctx context.Context, id int64, title, description *string) (int64, error)
	GetById(ctx context.Context, id int64) (*domain.Task, error)
}

type taskUseCase interface {
	Create(ctx context.Context, ownerID int64, title, description string) (int64, error)
	List(ctx context.Context, ownerID *int64) ([]*domain.Task, error)
	Get(ctx context.Context, id, ownerID int64) (*domain.Task, error)
	Delete(ctx context.Context, id, ownerID int64) error
	Update(ctx context.Context, id, ownerID int64, title, description *string) (int64, error)
}

type authClient interface {
	UserExists(ctx context.Context, userID int64) (bool, error)
}

type useCase struct {
	repo taskRepository
	auth authClient
}

func NewTaskUseCase(repo taskRepository, auth authClient) *useCase {
	return &useCase{repo: repo, auth: auth}
}

func (uc *useCase) Create(ctx context.Context, ownerID int64, title, description string) (int64, error) {
	if err := validateTitle(title); err != nil {
		return 0, err
	}
	if err := validateDescription(description); err != nil {
		return 0, err
	}
	if err := uc.ensureUserExists(ctx, ownerID); err != nil {
		return 0, err
	}

	return uc.repo.Create(ctx, ownerID, title, description)
}

func (uc *useCase) List(ctx context.Context, ownerID *int64) ([]*domain.Task, error) {
	if ownerID != nil {
		if err := uc.ensureUserExists(ctx, *ownerID); err != nil {
			return nil, err
		}
	}

	return uc.repo.List(ctx, ownerID)
}

func (uc *useCase) Get(ctx context.Context, id, ownerID int64) (*domain.Task, error) {
	if err := uc.ensureUserExists(ctx, ownerID); err != nil {
		return nil, err
	}

	task, err := uc.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.OwnerID != ownerID {
		return nil, domain.ErrTaskAccessDenied
	}

	return task, nil
}

func (uc *useCase) Delete(ctx context.Context, id, ownerID int64) error {
	if err := uc.ensureUserExists(ctx, ownerID); err != nil {
		return err
	}

	task, err := uc.repo.GetById(ctx, id)
	if err != nil {
		return err
	}
	if task.OwnerID != ownerID {
		return domain.ErrTaskAccessDenied
	}

	return uc.repo.Delete(ctx, id)
}

func (uc *useCase) Update(ctx context.Context, id, ownerID int64, title, description *string) (int64, error) {
	if title != nil {
		if err := validateTitle(*title); err != nil {
			return 0, err
		}
	}
	if description != nil {
		if err := validateDescription(*description); err != nil {
			return 0, err
		}
	}
	if err := uc.ensureUserExists(ctx, ownerID); err != nil {
		return 0, err
	}

	task, err := uc.repo.GetById(ctx, id)
	if err != nil {
		return 0, err
	}
	if task.OwnerID != ownerID {
		return 0, domain.ErrTaskAccessDenied
	}

	return uc.repo.Update(ctx, id, title, description)
}

const (
	maxTitleLen       = 100
	maxDescriptionLen = 1000
)

func (uc *useCase) ensureUserExists(ctx context.Context, userID int64) error {
	exists, err := uc.auth.UserExists(ctx, userID)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrInvalidOwnerID
	}

	return nil
}

func validateTitle(title string) error {
	if title == "" {
		return domain.ErrEmptyTitle
	}
	if utf8.RuneCountInString(title) > maxTitleLen {
		return domain.ErrTitleTooLong
	}

	return nil
}

func validateDescription(description string) error {
	if utf8.RuneCountInString(description) > maxDescriptionLen {
		return domain.ErrDescriptionTooLong
	}

	return nil
}
