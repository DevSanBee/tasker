package attachment

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

// ----------------------------------------------------
type AddAttachmentPayload struct {
	FileName string     `json:"fileName" validate:"required,min=1,max=255"`
	FileType string     `json:"fileType" validate:"required,min=1,max=100"`
	FileSize int64      `json:"fileSize" validate:"required,gt=0"`
	TodoID   uuid.UUID `json:"todoId" validate:"required,uuid"`
}

func (p *AddAttachmentPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type UpdateAttachmentPayload struct {
	FileName *string `json:"fileName" validate:"omitempty,min=1,max=255"`
}

func (p *UpdateAttachmentPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ----------------------------------------------------
type GetAttachmentsQuery struct {
	Page  *int       `json:"page" validate:"omitempty,min=1"`
	Limit *int       `json:"limit" validate:"omitempty,min=1,max=100"`
	TodoID uuid.UUID `json:"todoId" validate:"required,uuid"`
}

func (q *GetAttachmentsQuery) Validate() error {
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
type GetAttachmentByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *GetAttachmentByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}

// ----------------------------------------------------
type DeleteAttachmentByIDQuery struct {
	ID uuid.UUID `json:"id" validate:"required,uuid"`
}

func (q *DeleteAttachmentByIDQuery) Validate() error {
	validate := validator.New()
	return validate.Struct(q)
}