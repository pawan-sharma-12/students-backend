package storage

import "github.com/pawan-sharma-12/students-api/internal/types"

type Storage interface {
	CreateStudent (name, email string, age int16) (int64, error)
	GetStudentById(id int64) (types.Student, error)
	GetListStudents() ([]types.Student, error)
}