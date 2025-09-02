package di

import (
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"github.com/sandronister/api-gin-go/internal/usecase"
)

func CreateUseCase(conn connection.IGormConnection) *usecase.StudentUsecase {
	return usecase.NewStudentUsecase(CreateRepository(conn))
}
