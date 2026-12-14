package usecase

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"tasks/internal/domain"
)

func ptr[T any](v T) *T {
	return &v
}

func TestUseCase_Create(t *testing.T) {
	authErr := errors.New("auth error")
	repoErr := errors.New("repo error")

	maxTitle := strings.Repeat("a", maxTitleLen)
	tooLongTitle := strings.Repeat("a", maxTitleLen+1)
	maxDescription := strings.Repeat("a", maxDescriptionLen)
	tooLongDescription := strings.Repeat("a", maxDescriptionLen+1)

	tests := []struct {
		name    string
		ownerID int64
		title   string
		desc    string
		setup   func(repo *MocktaskRepository, auth *MockauthClient)
		wantID  int64
		wantErr error
	}{
		{
			name:    "empty title",
			ownerID: 1,
			title:   "",
			desc:    "description",
			wantErr: domain.ErrEmptyTitle,
		},
		{
			name:    "title at max length",
			ownerID: 1,
			title:   maxTitle,
			desc:    "description",
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(true, nil)
				repo.EXPECT().Create(gomock.Any(), int64(1), maxTitle, "description").Return(int64(10), nil)
			},
			wantID: 10,
		},
		{
			name:    "title too long",
			ownerID: 1,
			title:   tooLongTitle,
			desc:    "description",
			wantErr: domain.ErrTitleTooLong,
		},
		{
			name:    "empty description is allowed",
			ownerID: 1,
			title:   "title",
			desc:    "",
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(true, nil)
				repo.EXPECT().Create(gomock.Any(), int64(1), "title", "").Return(int64(11), nil)
			},
			wantID: 11,
		},
		{
			name:    "description at max length",
			ownerID: 1,
			title:   "title",
			desc:    maxDescription,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(true, nil)
				repo.EXPECT().Create(gomock.Any(), int64(1), "title", maxDescription).Return(int64(12), nil)
			},
			wantID: 12,
		},
		{
			name:    "description too long",
			ownerID: 1,
			title:   "title",
			desc:    tooLongDescription,
			wantErr: domain.ErrDescriptionTooLong,
		},
		{
			name:    "user does not exist",
			ownerID: 1,
			title:   "title",
			desc:    "description",
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(false, nil)
			},
			wantErr: domain.ErrInvalidOwnerID,
		},
		{
			name:    "auth error",
			ownerID: 1,
			title:   "title",
			desc:    "description",
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(false, authErr)
			},
			wantErr: authErr,
		},
		{
			name:    "repository error",
			ownerID: 1,
			title:   "title",
			desc:    "description",
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(true, nil)
				repo.EXPECT().Create(gomock.Any(), int64(1), "title", "description").Return(int64(0), repoErr)
			},
			wantErr: repoErr,
		},
		{
			name:    "success",
			ownerID: 1,
			title:   "title",
			desc:    "description",
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(1)).Return(true, nil)
				repo.EXPECT().Create(gomock.Any(), int64(1), "title", "description").Return(int64(42), nil)
			},
			wantID: 42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := NewMocktaskRepository(ctrl)
			auth := NewMockauthClient(ctrl)
			if tt.setup != nil {
				tt.setup(repo, auth)
			}

			uc := NewTaskUseCase(repo, auth)

			id, err := uc.Create(context.Background(), tt.ownerID, tt.title, tt.desc)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, tt.wantErr)
			}
			if id != tt.wantID {
				t.Fatalf("Create() id = %d, want %d", id, tt.wantID)
			}
		})
	}
}

func TestUseCase_List(t *testing.T) {
	authErr := errors.New("auth error")
	repoErr := errors.New("repo error")

	tasks := []*domain.Task{
		{ID: 1, OwnerID: 7, Title: "first", Description: "first description"},
		{ID: 2, OwnerID: 7, Title: "second", Description: "second description"},
	}
	owner := ptr(int64(7))

	tests := []struct {
		name      string
		ownerID   *int64
		setup     func(repo *MocktaskRepository, auth *MockauthClient)
		wantTasks []*domain.Task
		wantErr   error
	}{
		{
			name:    "owner is not specified",
			ownerID: nil,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				repo.EXPECT().List(gomock.Any(), gomock.Nil()).Return(tasks, nil)
			},
			wantTasks: tasks,
		},
		{
			name:    "owner exists",
			ownerID: owner,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().List(gomock.Any(), owner).Return(tasks, nil)
			},
			wantTasks: tasks,
		},
		{
			name:    "owner does not exist",
			ownerID: owner,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, nil)
			},
			wantErr: domain.ErrInvalidOwnerID,
		},
		{
			name:    "auth error",
			ownerID: owner,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, authErr)
			},
			wantErr: authErr,
		},
		{
			name:    "empty result",
			ownerID: owner,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().List(gomock.Any(), owner).Return([]*domain.Task{}, nil)
			},
			wantTasks: []*domain.Task{},
		},
		{
			name:    "repository error",
			ownerID: nil,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				repo.EXPECT().List(gomock.Any(), gomock.Nil()).Return(nil, repoErr)
			},
			wantErr: repoErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := NewMocktaskRepository(ctrl)
			auth := NewMockauthClient(ctrl)
			if tt.setup != nil {
				tt.setup(repo, auth)
			}

			uc := NewTaskUseCase(repo, auth)

			got, err := uc.List(context.Background(), tt.ownerID)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("List() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.wantTasks) {
				t.Fatalf("List() tasks = %v, want %v", got, tt.wantTasks)
			}
		})
	}
}

func TestUseCase_Get(t *testing.T) {
	authErr := errors.New("auth error")
	repoErr := errors.New("repo error")

	task := &domain.Task{ID: 1, OwnerID: 7, Title: "title", Description: "description"}
	foreignTask := &domain.Task{ID: 1, OwnerID: 8, Title: "title", Description: "description"}

	tests := []struct {
		name     string
		id       int64
		ownerID  int64
		setup    func(repo *MocktaskRepository, auth *MockauthClient)
		wantTask *domain.Task
		wantErr  error
	}{
		{
			name:    "user does not exist",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, nil)
			},
			wantErr: domain.ErrInvalidOwnerID,
		},
		{
			name:    "auth error",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, authErr)
			},
			wantErr: authErr,
		},
		{
			name:    "task not found",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(nil, domain.ErrTaskNotFound)
			},
			wantErr: domain.ErrTaskNotFound,
		},
		{
			name:    "repository error",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(nil, repoErr)
			},
			wantErr: repoErr,
		},
		{
			name:    "access denied",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(foreignTask, nil)
			},
			wantErr: domain.ErrTaskAccessDenied,
		},
		{
			name:    "success",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
			},
			wantTask: task,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := NewMocktaskRepository(ctrl)
			auth := NewMockauthClient(ctrl)
			if tt.setup != nil {
				tt.setup(repo, auth)
			}

			uc := NewTaskUseCase(repo, auth)

			got, err := uc.Get(context.Background(), tt.id, tt.ownerID)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.wantTask {
				t.Fatalf("Get() task = %v, want %v", got, tt.wantTask)
			}
		})
	}
}

func TestUseCase_Delete(t *testing.T) {
	authErr := errors.New("auth error")
	repoErr := errors.New("repo error")

	task := &domain.Task{ID: 1, OwnerID: 7, Title: "title", Description: "description"}
	foreignTask := &domain.Task{ID: 1, OwnerID: 8, Title: "title", Description: "description"}

	tests := []struct {
		name    string
		id      int64
		ownerID int64
		setup   func(repo *MocktaskRepository, auth *MockauthClient)
		wantErr error
	}{
		{
			name:    "user does not exist",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, nil)
			},
			wantErr: domain.ErrInvalidOwnerID,
		},
		{
			name:    "auth error",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, authErr)
			},
			wantErr: authErr,
		},
		{
			name:    "task not found",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(nil, domain.ErrTaskNotFound)
			},
			wantErr: domain.ErrTaskNotFound,
		},
		{
			name:    "repository get error",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(nil, repoErr)
			},
			wantErr: repoErr,
		},
		{
			name:    "access denied",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(foreignTask, nil)
			},
			wantErr: domain.ErrTaskAccessDenied,
		},
		{
			name:    "repository delete error",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Delete(gomock.Any(), int64(1)).Return(repoErr)
			},
			wantErr: repoErr,
		},
		{
			name:    "success",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Delete(gomock.Any(), int64(1)).Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := NewMocktaskRepository(ctrl)
			auth := NewMockauthClient(ctrl)
			if tt.setup != nil {
				tt.setup(repo, auth)
			}

			uc := NewTaskUseCase(repo, auth)

			err := uc.Delete(context.Background(), tt.id, tt.ownerID)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestUseCase_Update(t *testing.T) {
	authErr := errors.New("auth error")
	repoErr := errors.New("repo error")

	maxTitle := strings.Repeat("a", maxTitleLen)
	tooLongTitle := strings.Repeat("a", maxTitleLen+1)
	maxDescription := strings.Repeat("a", maxDescriptionLen)
	tooLongDescription := strings.Repeat("a", maxDescriptionLen+1)

	task := &domain.Task{ID: 1, OwnerID: 7, Title: "title", Description: "description"}
	foreignTask := &domain.Task{ID: 1, OwnerID: 8, Title: "title", Description: "description"}

	tests := []struct {
		name    string
		id      int64
		ownerID int64
		title   *string
		desc    *string
		setup   func(repo *MocktaskRepository, auth *MockauthClient)
		wantID  int64
		wantErr error
	}{
		{
			name:    "empty title",
			id:      1,
			ownerID: 7,
			title:   ptr(""),
			wantErr: domain.ErrEmptyTitle,
		},
		{
			name:    "title too long",
			id:      1,
			ownerID: 7,
			title:   ptr(tooLongTitle),
			wantErr: domain.ErrTitleTooLong,
		},
		{
			name:    "description too long",
			id:      1,
			ownerID: 7,
			desc:    ptr(tooLongDescription),
			wantErr: domain.ErrDescriptionTooLong,
		},
		{
			name:    "user does not exist",
			id:      1,
			ownerID: 7,
			title:   ptr("new title"),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, nil)
			},
			wantErr: domain.ErrInvalidOwnerID,
		},
		{
			name:    "auth error",
			id:      1,
			ownerID: 7,
			title:   ptr("new title"),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(false, authErr)
			},
			wantErr: authErr,
		},
		{
			name:    "task not found",
			id:      1,
			ownerID: 7,
			title:   ptr("new title"),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(nil, domain.ErrTaskNotFound)
			},
			wantErr: domain.ErrTaskNotFound,
		},
		{
			name:    "access denied",
			id:      1,
			ownerID: 7,
			title:   ptr("new title"),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(foreignTask, nil)
			},
			wantErr: domain.ErrTaskAccessDenied,
		},
		{
			name:    "repository update error",
			id:      1,
			ownerID: 7,
			title:   ptr("new title"),
			desc:    ptr("new description"),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Update(gomock.Any(), int64(1), ptr("new title"), ptr("new description")).Return(int64(0), repoErr)
			},
			wantErr: repoErr,
		},
		{
			name:    "title at max length",
			id:      1,
			ownerID: 7,
			title:   ptr(maxTitle),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Update(gomock.Any(), int64(1), ptr(maxTitle), gomock.Nil()).Return(int64(1), nil)
			},
			wantID: 1,
		},
		{
			name:    "description at max length",
			id:      1,
			ownerID: 7,
			desc:    ptr(maxDescription),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Update(gomock.Any(), int64(1), gomock.Nil(), ptr(maxDescription)).Return(int64(1), nil)
			},
			wantID: 1,
		},
		{
			name:    "nothing to update",
			id:      1,
			ownerID: 7,
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Update(gomock.Any(), int64(1), gomock.Nil(), gomock.Nil()).Return(int64(1), nil)
			},
			wantID: 1,
		},
		{
			name:    "success",
			id:      1,
			ownerID: 7,
			title:   ptr("new title"),
			desc:    ptr("new description"),
			setup: func(repo *MocktaskRepository, auth *MockauthClient) {
				auth.EXPECT().UserExists(gomock.Any(), int64(7)).Return(true, nil)
				repo.EXPECT().GetById(gomock.Any(), int64(1)).Return(task, nil)
				repo.EXPECT().Update(gomock.Any(), int64(1), ptr("new title"), ptr("new description")).Return(int64(1), nil)
			},
			wantID: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := NewMocktaskRepository(ctrl)
			auth := NewMockauthClient(ctrl)
			if tt.setup != nil {
				tt.setup(repo, auth)
			}

			uc := NewTaskUseCase(repo, auth)

			id, err := uc.Update(context.Background(), tt.id, tt.ownerID, tt.title, tt.desc)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, tt.wantErr)
			}
			if id != tt.wantID {
				t.Fatalf("Update() id = %d, want %d", id, tt.wantID)
			}
		})
	}
}
