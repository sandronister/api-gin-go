package di

import (
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"github.com/sandronister/api-gin-go/internal/infra/database/repository"
	portRepository "github.com/sandronister/api-gin-go/internal/repository"
)

func CreateRepository(conn connection.IGormConnection) portRepository.IStudent {
	return repository.NewStudentRepository(conn)
}
