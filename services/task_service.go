package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"app/models"

	"go.laravel.com/db"
)

var ErrTaskNotFound = errors.New("Task not found")

type UpdateTaskInput struct {
	Title       *string
	Description *string
	Completed   *bool
}

type TaskService struct{}

func NewTaskService() *TaskService {
	return &TaskService{}
}

func (s *TaskService) List(ctx context.Context) ([]models.Task, error) {
	return db.Table("tasks").OrderByDesc("id").Get[models.Task](ctx)
}

func (s *TaskService) Create(ctx context.Context, title, description string) (models.Task, error) {
	now := time.Now()
	var task models.Task

	err := db.Table("tasks").
		Select("id", "title", "description", "completed").
		InsertReturningInto(ctx, &task, db.Values{
			"title":       title,
			"description": description,
			"completed":   false,
			"created_at":  now,
			"updated_at":  now,
		})

	return task, err
}

func (s *TaskService) Find(ctx context.Context, id string) (models.Task, error) {
	task, err := db.Table("tasks").
		Find[models.Task](ctx, id)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Task{}, ErrTaskNotFound
	}

	return task, err
}

func (s *TaskService) Update(ctx context.Context, id string, input UpdateTaskInput) (models.Task, error) {
	values := db.Values{
		"updated_at": time.Now(),
	}

	if input.Title != nil {
		values["title"] = *input.Title
	}

	if input.Description != nil {
		values["description"] = *input.Description
	}

	if input.Completed != nil {
		values["completed"] = *input.Completed
	}

	affected, err := db.Table("tasks").
		WhereEq("id", id).
		Update(ctx, values)

	if err != nil {
		return models.Task{}, err
	}

	if affected == 0 {
		return models.Task{}, ErrTaskNotFound
	}

	return s.Find(ctx, id)
}

func (s *TaskService) Delete(ctx context.Context, id string) error {
	affected, err := db.Table("tasks").
		WhereEq("id", id).
		Delete(ctx)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrTaskNotFound
	}
	return nil
}
