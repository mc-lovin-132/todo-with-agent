package delivery

import (
	"context"

	tasksv1 "tasks/gen"
	"tasks/internal/domain"
)

type taskUseCase interface {
	Create(ctx context.Context, ownerID int64, title, description string) (int64, error)
	List(ctx context.Context, ownerID *int64) ([]*domain.Task, error)
	Get(ctx context.Context, id, ownerID int64) (*domain.Task, error)
	Delete(ctx context.Context, id, ownerID int64) error
	Update(ctx context.Context, id, ownerID int64, title, description *string) (int64, error)
}

type TaskHandler struct {
	tasksv1.UnimplementedTaskServiceServer
	uc taskUseCase
}

func NewTaskHandler(uc taskUseCase) *TaskHandler {
	return &TaskHandler{uc: uc}
}

func (h *TaskHandler) Create(ctx context.Context, req *tasksv1.CreateRequest) (*tasksv1.CreateResponse, error) {
	id, err := h.uc.Create(ctx, req.GetOwnerId(), req.GetTitle(), req.GetDescription())
	if err != nil {
		return nil, err
	}

	return &tasksv1.CreateResponse{Id: id}, nil
}

func (h *TaskHandler) List(ctx context.Context, req *tasksv1.ListRequest) (*tasksv1.ListResponse, error) {
	tasks, err := h.uc.List(ctx, req.OwnerId)
	if err != nil {
		return nil, err
	}

	resp := make([]*tasksv1.Task, 0, len(tasks))
	for _, t := range tasks {
		resp = append(resp, toProto(t))
	}

	return &tasksv1.ListResponse{Tasks: resp}, nil
}

func (h *TaskHandler) Get(ctx context.Context, req *tasksv1.GetRequest) (*tasksv1.GetResponse, error) {
	task, err := h.uc.Get(ctx, req.GetId(), req.GetOwnerId())
	if err != nil {
		return nil, err
	}

	return &tasksv1.GetResponse{Task: toProto(task)}, nil
}

func (h *TaskHandler) Delete(ctx context.Context, req *tasksv1.DeleteRequest) (*tasksv1.DeleteResponse, error) {
	if err := h.uc.Delete(ctx, req.GetId(), req.GetOwnerId()); err != nil {
		return nil, err
	}

	return &tasksv1.DeleteResponse{}, nil
}

func (h *TaskHandler) Update(ctx context.Context, req *tasksv1.UpdateRequest) (*tasksv1.UpdateResponse, error) {
	id, err := h.uc.Update(ctx, req.GetId(), req.GetOwnerId(), req.Title, req.Description)
	if err != nil {
		return nil, err
	}

	return &tasksv1.UpdateResponse{Id: id}, nil
}

func toProto(t *domain.Task) *tasksv1.Task {
	return &tasksv1.Task{
		Id:          t.ID,
		OwnerId:     t.OwnerID,
		Title:       t.Title,
		Description: t.Description,
	}
}
