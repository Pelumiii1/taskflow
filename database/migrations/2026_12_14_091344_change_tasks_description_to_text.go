package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func changeTasksDescriptionToText(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.Text("description").Change()
	})
}
