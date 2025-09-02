package server

import "github.com/sandronister/api-gin-go/internal/infra/web/handler"

func (s *Server) AddStudentRoutes(studentHandler *handler.StudentHandler) {
	studentGroup := s.router.Group("/students")
	{
		studentGroup.POST("/", studentHandler.Create)
		studentGroup.GET("/", studentHandler.GetAll)
		studentGroup.GET("/:id", studentHandler.GetByID)
		studentGroup.PUT("/:id", studentHandler.Update)
		studentGroup.DELETE("/:id", studentHandler.Delete)
		studentGroup.GET("/name/:name", studentHandler.FindByName)
	}
}
