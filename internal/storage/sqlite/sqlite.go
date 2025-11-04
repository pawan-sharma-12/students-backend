package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pawan-sharma-12/students-api/internal/config"
	"github.com/pawan-sharma-12/students-api/internal/types"
)

type Sqlite struct {
	Db *sql.DB

}



func New (cfg *config.Config) (*Sqlite, error){
	db, err := sql.Open("sqlite3", cfg.Storage_path)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`Create table if not exists students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		age INTEGER NOT NULL
		);`)
	if err != nil {
		return nil, err
	}
	return &Sqlite{
		Db : db,
	}, nil
}
func (s *Sqlite) CreateStudent (name, email string, age int16) (int64, error) {
	stmt, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	res, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}
	lastId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return lastId, nil
}
func  (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1")
	var student types.Student
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()
	err  = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err = sql.ErrNoRows; err != nil {
		return types.Student{}, fmt.Errorf("student with id %d not found", id)
		}
		return types.Student{},fmt.Errorf("failed to get student by id: %v", err)
	}
	
	return student, nil
}

func  (s *Sqlite) GetListStudents() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email, age FROM students")
	var studentsList []types.Student
	if err != nil {
		return []types.Student{}, err
	}
	defer stmt.Close()
	rows, err  := stmt.Query()
	if err != nil {
		return []types.Student{},fmt.Errorf("failed to get students list: %v", err)
	}
	defer rows.Close()
	for rows.Next(){
		var student types.Student
		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return []types.Student{}, fmt.Errorf("failed to scan student row: %v", err)
		}
		studentsList = append(studentsList, student)
	}
	return studentsList, nil
}