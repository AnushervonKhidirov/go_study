package model

import (
	"time"
)

type Task struct {
	Id          int       `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateTask struct {
	Title       string  `validate:"required"`
	Description *string `validate:"required"`
	Completed   bool    `validate:"required,boolean"`
}
