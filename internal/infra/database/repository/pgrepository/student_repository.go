package pgrepository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandronister/api-gin-go/internal/infra/database/connection"
	"github.com/sandronister/api-gin-go/internal/infra/database/entity"
)

type StudentRepository struct {
	db *pgxpool.Pool
}

func NewStudentRepository(conn connection.IPgxConnection) *StudentRepository {
	db := conn.GetConnection()
	return &StudentRepository{db: db}
}

func (r *StudentRepository) FindByName(name string) (*entity.Student, error) {
	var student entity.Student
	err := r.db.QueryRow(context.Background(), "SELECT id, name, cpf, rg FROM students WHERE name=$1", name).Scan(&student.ID, &student.Name, &student.CPF, &student.RG)
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *StudentRepository) CreateStudent(student *entity.Student) error {
	_, err := r.db.Exec(context.Background(), "INSERT INTO students (name, cpf, rg) VALUES ($1, $2, $3)", student.Name, student.CPF, student.RG)
	return err
}

func (r *StudentRepository) GetStudent(id string) (*entity.Student, error) {
	var student entity.Student
	err := r.db.QueryRow(context.Background(), "SELECT id, name, cpf, rg FROM students WHERE id=$1", id).Scan(&student.ID, &student.Name, &student.CPF, &student.RG)
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *StudentRepository) UpdateStudent(student *entity.Student) error {
	_, err := r.db.Exec(context.Background(), "UPDATE students SET name=$1, cpf=$2, rg=$3 WHERE id=$4", student.Name, student.CPF, student.RG, student.ID)
	return err
}

func (r *StudentRepository) DeleteStudent(id string) error {
	_, err := r.db.Exec(context.Background(), "DELETE FROM students WHERE id=$1", id)
	return err
}

func (r *StudentRepository) FindAll() ([]entity.Student, error) {
	rows, err := r.db.Query(context.Background(), "SELECT id, name, cpf, rg FROM students")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []entity.Student
	for rows.Next() {
		var student entity.Student
		if err := rows.Scan(&student.ID, &student.Name, &student.CPF, &student.RG); err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return students, nil
}
