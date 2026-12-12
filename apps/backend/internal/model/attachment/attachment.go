package attachment

import (
	"github.com/DevSanBee/go-tasker/internal/model"
	"github.com/google/uuid"
)

type Attachment struct {
	model.Base
	Name     string  `json:"name" db:"name"`
	TodoID   uuid.UUID `json:"todoId" db:"todo_id"`
	MimeType string  `json:"mimeType" db:"mime_type"`
	FileSize int64   `json:"fileSize" db:"file_size"`
	UploadedBy string  `json:"uploadedBy" db:"uploaded_by"`

}