package category

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

// ----------------------------------------------------
type AddCategoryPayload struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	Color string `json:"color" validate:"required,min=1,max=20"`
	Description *string `json:"description" validate:"omitempty,min=1,max=255"`
}

func (p *AddCategoryPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type UpdateCategoryPayload struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
	Name *string `json:"name" validate:"omitempty,min=2,max=100"`
	Color *string `json:"color" validate:"omitempty,min=1,max=20"`
	Description *string `json:"description" validate:"omitempty,min=1,max=255"`
}

func (p *UpdateCategoryPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type GetCategoriesQuery struct {
	Page  *int `json:"page" validate:"omitempty,min=1"`
	Limit *int `json:"limit" validate:"omitempty,min=1,max=100"`
}

func (q *GetCategoriesQuery) Validate() error {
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
	return nil
}

// ----------------------------------------------------
type GetCategoryByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *GetCategoryByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}

// ----------------------------------------------------
type DeleteCategoryByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *DeleteCategoryByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}
