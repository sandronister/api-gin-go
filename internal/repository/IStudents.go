package repository

import "github.com/sandronister/api-gin-go/internal/infra/database/entity"

type IStudent interface {
	CreateStudent(student *entity.Student) error
	GetStudent(id string) (*entity.Student, error)
	UpdateStudent(student *entity.Student) error
	DeleteStudent(id string) error
	FindAll() ([]entity.Student, error)
	FindByName(name string) (*entity.Student, error)
}
