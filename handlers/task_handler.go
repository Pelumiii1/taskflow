package handlers

import (
	"errors"

	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type TaskListResponse struct {
	Success bool          `json:"success"`
	Data    []models.Task `json:"data"`
}

type TaskHandler struct {
	service *services.TaskService
}

func NewTaskHandler(service *services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateTaskRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Completed   *bool   `json:"completed"`
}

// @Summary      List all tasks
// @Tags         Tasks
// @Produce      json
// @Success      200  {object}  TaskListResponse
// @Router       /api/tasks [get]
func (h *TaskHandler) Index(r *web.Request) *web.Response {
	tasks, err := h.service.List(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"data":    tasks,
	})
}

func (h *TaskHandler) Show(r *web.Request) *web.Response {
	id := r.PathValue("id")

	task, err := h.service.Find(r, id)
	if errors.Is(err, services.ErrTaskNotFound) {
		return web.JSON(map[string]any{
			"success": false,
			"message": "Task not found",
		}).WithStatus(404)
	}

	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"data":    task,
	})
}

func (h *TaskHandler) Store(r *web.Request) *web.Response {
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

	task, err := h.service.Create(r, input.Title, input.Description)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"message": "Task created successfully",
		"data":    task,
	}).WithStatus(201)
}

func (h *TaskHandler) Update(r *web.Request) *web.Response {
	id := r.PathValue("id")

	input, err := r.Bind[services.UpdateTaskInput]()
	if err != nil {
		return web.Fail(err)
	}

	if input.Title != nil && *input.Title == "" {
		return web.JSON(map[string]any{
			"success": false,
			"message": "Task title cannot be empty",
		}).WithStatus(422)
	}

	task, err := h.service.Update(r, id, services.UpdateTaskInput{
		Title:       input.Title,
		Description: input.Description,
		Completed:   input.Completed,
	})

	if errors.Is(err, services.ErrTaskNotFound) {
		return web.JSON(map[string]any{
			"success": false,
			"message": "Task not found",
		}).WithStatus(404)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"message": "Task updated successfully",
		"data":    task,
	})
}

func (h *TaskHandler) Delete(r *web.Request) *web.Response {
	id := r.PathValue("id")

	err := h.service.Delete(r, id)

	if errors.Is(err, services.ErrTaskNotFound) {
		return web.JSON(map[string]any{
			"success": false,
			"message": "Task not found",
		}).WithStatus(404)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success": true,
		"message": "Task deleted successfully",
	})
}
