package db

import (
	"context"
	"task_tracker/internal/model"
)

const getTasksByIdQuery = `SELECT id, title, description, completed, created_at, updated_at FROM tasks WHERE id = $1;`

func (q *Query) GetTasks(ctx *context.Context, id int) (*model.Task, error) {
	row := q.conn.QueryRow(*ctx, getTasksByIdQuery, id)

	var task model.Task
	err := row.Scan(&task.Id, &task.Title, &task.Description, &task.Completed, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &task, nil
}
