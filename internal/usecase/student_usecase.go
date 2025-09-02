package usecase

import (
	"github.com/sandronister/api-gin-go/internal/dto"
	"github.com/sandronister/api-gin-go/internal/infra/database/entity"
	"github.com/sandronister/api-gin-go/internal/repository"
)

type StudentUsecase struct {
	repository repository.IStudent
}

func NewStudentUsecase(r repository.IStudent) *StudentUsecase {
	return &StudentUsecase{
		repository: r,
	}
}

func (s *StudentUsecase) CreateStudent(dto dto.Student) error {

	student := &entity.Student{
		ID:   dto.ID,
		Name: dto.Name,
		CPF:  dto.CPF,
		RG:   dto.RG,
	}

	if err := s.repository.CreateStudent(student); err != nil {
		return err
	}
	return nil
}

func (s *StudentUsecase) FindAll() ([]dto.Student, error) {

	students, err := s.repository.FindAll()
	if err != nil {
		return nil, err
	}
	var result []dto.Student
	for _, student := range students {
		result = append(result, dto.Student{
			ID:   student.ID,
			Name: student.Name,
			CPF:  student.CPF,
			RG:   student.RG,
		})
	}
	return result, nil
}

func (s *StudentUsecase) GetStudent(id string) (*dto.Student, error) {
	student, err := s.repository.GetStudent(id)
	if err != nil {
		return nil, err
	}
	return &dto.Student{
		ID:   student.ID,
		Name: student.Name,
		CPF:  student.CPF,
		RG:   student.RG,
	}, nil
}

func (s *StudentUsecase) UpdateStudent(dto dto.Student) error {

	student := &entity.Student{
		ID:   dto.ID,
		Name: dto.Name,
		CPF:  dto.CPF,
		RG:   dto.RG,
	}

	if err := s.repository.UpdateStudent(student); err != nil {
		return err
	}
	return nil
}

func (s *StudentUsecase) DeleteStudent(id string) error {
	if err := s.repository.DeleteStudent(id); err != nil {
		return err
	}
	return nil
}

func (s *StudentUsecase) FindByName(name string) (*dto.Student, error) {
	student, err := s.repository.FindByName(name)
	if err != nil {
		return nil, err
	}
	return &dto.Student{
		ID:   student.ID,
		Name: student.Name,
		CPF:  student.CPF,
		RG:   student.RG,
	}, nil
}
