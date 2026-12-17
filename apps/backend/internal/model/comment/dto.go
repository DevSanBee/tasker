package comment

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

// ----------------------------------------------------
type AddCommentPayload struct {
	Content string     `json:"content" validate:"required,min=1,max=1000"`
	TodoID  uuid.UUID `json:"todoId" validate:"required,uuid"`
}

func (p *AddCommentPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type UpdateCommentPayload struct {
	Content *string `json:"content" validate:"omitempty,min=1,max=1000"`
}

func (p *UpdateCommentPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type GetCommentsQuery struct {
	Page  *int       `json:"page" validate:"omitempty,min=1"`
	Limit *int       `json:"limit" validate:"omitempty,min=1,max=100"`
	TodoID uuid.UUID `json:"todoId" validate:"required,uuid"`
}

func (q *GetCommentsQuery) Validate() error {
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
type GetCommentByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *GetCommentByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}

// ----------------------------------------------------
type DeleteCommentByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *DeleteCommentByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}
