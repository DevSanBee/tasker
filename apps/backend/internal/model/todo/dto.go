package todo

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"time"
)

// ----------------------------------------------------
type CreateTodoPayload struct {
	Title        string     `json:"title" validate:"required,min=1,max=255"`
	Description  *string    `json:"description" validate:"omitempty,max=1000"`
	Priority     *Priority  `json:"priority" validate:"required,oneof=low medium high"`
	DueDate      *time.Time `json:"dueDate" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	ParentTodoID *uuid.UUID `json:"parentTodoId" validate:"omitempty,uuid"`
	CategoryID   *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	Metadata     *Metadata  `json:"metadata" validate:"omitempty,dive"`
}

func (p *CreateTodoPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type UpdateTodoPayload struct {
	Title        *string    `json:"title" validate:"omitempty,min=1,max=255"`
	Description  *string    `json:"description" validate:"omitempty,max=1000"`
	Status       *Status    `json:"status" validate:"omitempty,oneof=draft active completed archived"`
	Priority     *Priority  `json:"priority" validate:"omitempty,oneof=low medium high"`
	DueDate      *time.Time `json:"dueDate" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	ParentTodoID *uuid.UUID `json:"parentTodoId" validate:"omitempty,uuid"`
	CategoryID   *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	Metadata     *Metadata  `json:"metadata" validate:"omitempty,dive"`
}

func (p *UpdateTodoPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------

type GetTodosQuery struct {
	Page         *int       `json:"page" validate:"omitempty,min=1"`
	Limit        *int       `json:"limit" validate:"omitempty,min=1,max=100"`
	Sort         *string    `json:"sort" validate:"omitempty,oneof=created_at updated_at due_date priority title"`
	Status       *Status    `json:"status" validate:"omitempty,oneof=draft active completed archived"`
	Order        *string    `json:"order" validate:"omitempty,oneof=asc desc"`
	Priority     *Priority  `json:"priority" validate:"omitempty,oneof=low medium high"`
	CategoryID   *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	ParentTodoID *uuid.UUID `json:"parentTodoId" validate:"omitempty,uuid"`
	DueFrom      *time.Time `json:"dueFrom" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	DueTo        *time.Time `json:"dueTo" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	Overdue      *bool      `json:"overdue" validate:"omitempty"`
	Completed    *bool      `json:"completed" validate:"omitempty"`
	Search       *string    `json:"search" validate:"omitempty,min=1,max=255"`
}

func (q *GetTodosQuery) Validate() error {
	validate := validator.New()
	if err := validate.Struct(q); err != nil {
		return err
	}
	if q.Page == nil {
		defaultPage := 1
		q.Page = &defaultPage
	}
	if q.Limit == nil {
		defaultLimit := 10
		q.Limit = &defaultLimit
	}
	if q.Sort == nil {
		defaultSort := "created_at"
		q.Sort = &defaultSort
	}
	if q.Order == nil {
		defaultOrder := "desc"
		q.Order = &defaultOrder
	}
	return nil
}

type GetTodoByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *GetTodoByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}

type DeleteTodoByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *DeleteTodoByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}

type GetTodosStat struct {}

func (q *GetTodosStat) Validate() error {
	return nil
}
