package di

import (
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"github.com/sandronister/api-gin-go/internal/infra/web/server"
)

func CreateServer(conn connection.IGormConnection) *server.Server {
	studentHandler := CreateStudentHandler(conn)
	server := server.NewServer(":8080")
	server.AddStudentRoutes(studentHandler)
	return server
}
