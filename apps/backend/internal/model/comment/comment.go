package comment

import (
	"github.com/DevSanBee/go-tasker/internal/model"
	"github.com/google/uuid"
)

type Comment struct {
	model.Base
	UserID  string  `json:"userId" db:"user_id"`
	TodoID  uuid.UUID `json:"todoId" db:"todo_id"`
	Content string  `json:"content" db:"content"`
}