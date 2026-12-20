package repository

import "github.com/DevSanBee/go-tasker/internal/server"

type Repositories struct{
	Todo *TodoRepository
}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{
		Todo: NewTodoRepository(s),
	}
}
