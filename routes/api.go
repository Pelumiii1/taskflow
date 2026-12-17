package routes

import (
	_ "app/docs"
	"app/handlers"
	"app/services"

	httpSwagger "github.com/swaggo/http-swagger"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	taskService := services.NewTaskService()
	taskHandler := handlers.NewTaskHandler(taskService)

	route.Get("/version", version)
	route.Get("/health", health)
	route.Get("/tasks", taskHandler.Index)
	route.Post("/tasks", taskHandler.Store)
	route.Get("/tasks/{id}", taskHandler.Show)
	route.Patch("/tasks/{id}", taskHandler.Update)
	route.Delete("/tasks/{id}", taskHandler.Delete)

	// Mount Swagger UI
	route.Handle("/swagger/{path...}", httpSwagger.WrapHandler)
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
