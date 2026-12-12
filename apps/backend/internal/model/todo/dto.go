package todo

import (
	"github.com/go-playground/validator/v10"
)

// ----------------------------------------------------
type CreateTodoPayload struct {
	Title        string    `json:"title" validate:"required,min=1,max=255"`
	Description  *string   `json:"description" validate:"omitempty,max=1000"`
	Priority     *Priority `json:"priority" validate:"required,oneof=low medium high"`
	DueDate      *string   `json:"dueDate" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	ParentTodoID *string   `json:"parentTodoId" validate:"omitempty,uuid"`
	CategoryID   *string   `json:"categoryId" validate:"omitempty,uuid"`
	Metadata     *Metadata `json:"metadata" validate:"omitempty,dive"`
	SortOrder    *int      `json:"sortOrder" validate:"omitempty,min=0"`
}

func (p *CreateTodoPayload) Validate() error {
	validate := validator.New()

	if err := validate.Struct(p); err != nil {
		return err
	}
	return nil
}

// ----------------------------------------------------
type UpdateTodoPayload struct {
	Title        *string   `json:"title" validate:"omitempty,min=1,max=255"`
	Description  *string   `json:"description" validate:"omitempty,max=1000"`
	Status       *Status   `json:"status" validate:"omitempty,oneof=draft active completed archived"`
	Priority     *Priority `json:"priority" validate:"omitempty,oneof=low medium high"`
	DueDate      *string   `json:"dueDate" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	ParentTodoID *string   `json:"parentTodoId" validate:"omitempty,uuid"`
	CategoryID   *string   `json:"categoryId" validate:"omitempty,uuid"`
	Metadata     *Metadata `json:"metadata" validate:"omitempty,dive"`
	SortOrder    *int      `json:"sortOrder" validate:"omitempty,min=0"`
}

func (p *UpdateTodoPayload) Validate() error {
	validate := validator.New()
	if err := validate.Struct(p); err != nil {
		return err
	}
	return nil
}
