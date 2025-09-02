package repository

import (
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"github.com/sandronister/api-gin-go/internal/infra/database/entity"
	"github.com/sandronister/api-gin-go/internal/repository"
)

type StudentRepository struct {
	*abstractRepo
}

func NewStudentRepository(connection connection.IGormConnection) repository.IStudent {
	return &StudentRepository{
		abstractRepo: newAbstractRepo(connection),
	}
}

func (r *StudentRepository) FindByName(name string) (*entity.Student, error) {
	var student entity.Student
	err := r.Find(&student, "name = ?", name)
	return &student, err
}

func (r *StudentRepository) GetStudent(id string) (*entity.Student, error) {
	var student entity.Student
	err := r.Find(&student, "id = ?", id)
	return &student, err
}

func (r *StudentRepository) CreateStudent(student *entity.Student) error {
	return r.Create(student)
}

func (r *StudentRepository) UpdateStudent(student *entity.Student) error {
	err := r.Find(&entity.Student{}, student.ID)
	if err != nil {
		return err
	}
	return r.Update(student)
}

func (r *StudentRepository) DeleteStudent(id string) error {
	var student entity.Student
	err := r.Find(&student, "id = ?", id)
	if err != nil {
		return err
	}
	return r.Delete(&student)
}

func (r *StudentRepository) FindAll() ([]entity.Student, error) {
	var students []entity.Student
	err := r.Find(&students)
	return students, err
}
