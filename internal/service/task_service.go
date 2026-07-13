package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/nxthxnael/task-api-go/ent"
)

// CreateTask Input defines the fields needed to create a task
type CreateTaskInput struct {
	Title       string
	Description *string
}

// TaskService enables the task services via the Ent client to communicate with the database
type TaskService struct {
	client *ent.Client
}

func NewTaskService(client *ent.Client) *TaskService {
	return &TaskService{client: client}
}

func (s *TaskService) CreateTask(ctx context.Context, ownerID uuid.UUID, input CreateTaskInput) (*ent.Task, error) {
	task, err := s.client.Task.Create().
		SetOwnerID(ownerID).
		SetTitle(input.Title).
		SetNillableDescription(input.Description).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return task, err
}
