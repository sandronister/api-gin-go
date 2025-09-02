package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sandronister/api-gin-go/internal/dto"
	"github.com/sandronister/api-gin-go/internal/usecase"
)

type StudentHandler struct {
	usecase *usecase.StudentUsecase
}

func NewStudentHandler(u *usecase.StudentUsecase) *StudentHandler {
	return &StudentHandler{
		usecase: u,
	}
}

func (h *StudentHandler) Create(c *gin.Context) {
	var dto dto.Student
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := h.usecase.CreateStudent(dto); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusCreated, dto)
}

func (h *StudentHandler) GetAll(c *gin.Context) {
	students, err := h.usecase.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, students)
}

func (h *StudentHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	student, err := h.usecase.GetStudent(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, student)
}

func (h *StudentHandler) Update(c *gin.Context) {
	var dto dto.Student
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := h.usecase.UpdateStudent(dto); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto)
}

func (h *StudentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.usecase.DeleteStudent(id); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (h *StudentHandler) FindByName(c *gin.Context) {
	name := c.Param("name")
	students, err := h.usecase.FindByName(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, students)
}
