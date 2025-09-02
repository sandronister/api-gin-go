package server

import "github.com/gin-gonic/gin"

type Server struct {
	router  *gin.Engine
	webPort string
}

func NewServer(webPort string) *Server {
	router := gin.Default()
	return &Server{
		router:  router,
		webPort: webPort,
	}
}

func (s *Server) Start() error {
	return s.router.Run(":" + s.webPort)
}
