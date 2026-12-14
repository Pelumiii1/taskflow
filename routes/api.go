package routes

import (
	"time"

	"app/models"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/health", health)
	route.Get("/tasks", getTasks)
	route.Post("/tasks", createTask)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]interface{}{
		"success":     true,
		"message":     "TaskFlow API is running",
		"application": "TaskFlow",
	})
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func getTasks(r *web.Request) *web.Response {
	tasks, err := db.Table("tasks").
		OrderByDesc("id").
		Get[models.Task](r)

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"data":    tasks,
	})
}

func createTask(r *web.Request) *web.Response {
	input, err := r.Bind[CreateTaskRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if input.Title == "" {
		return web.JSON(map[string]any{
			"success": false,
			"message": "Task title is required",
		})
	}

	now := time.Now()

	var task models.Task

	err = db.Table("tasks").
		Select("id", "title", "description", "completed").
		InsertReturningInto(r, &task, db.Values{
			"title":       input.Title,
			"description": input.Description,
			"completed":   false,
			"created_at":  now,
			"updated_at":  now,
		})

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"message": "Task created successfully",
		"data":    task,
	})
}
