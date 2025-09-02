package di

import (
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"github.com/sandronister/api-gin-go/internal/infra/web/handler"
)

func CreateStudentHandler(conn connection.IGormConnection) *handler.StudentHandler {
	return handler.NewStudentHandler(CreateUseCase(conn))
}
