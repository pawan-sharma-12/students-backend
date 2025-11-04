package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/pawan-sharma-12/students-api/internal/storage"
	"github.com/pawan-sharma-12/students-api/internal/types"
	"github.com/pawan-sharma-12/students-api/internal/utils/response"
)

func New (storage storage.Storage)  http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		slog.Info("Creating a new student...")
		var student types.Student 
		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF)  {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("request body is empty")))
			return 
		}
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid request body: %v", err.Error())))
		}
		//request validation 
		if err := validator.New().Struct(student); err != nil {
			validationErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationErrors(validationErrs))
			return
		}
		//resource creation
		lastID, err := storage.CreateStudent(student.Name, student.Email, student.Age)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to create student: %v", err.Error())))
			return
		}
		slog.Info("Student created successfully", slog.Int64("id", lastID))
		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastID})

}

}
func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request){
		id := r.PathValue("id")
		slog.Info("Finding  student by ID...", slog.String("id", id))
		studentId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			slog.Error("Invalid student ID", slog.String("id", id), slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid student id: %v", err.Error())))
			return
		}
		student, err := storage.GetStudentById(studentId)
		if err != nil {
			slog.Error("Student not found", slog.Int64("id", studentId), slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("student not found: %v", err.Error())))
			return
		}
		response.WriteJson(w, http.StatusOK, student)
	}
}

func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request){
		slog.Info("Fetching list of students...")
		students, err := storage.GetListStudents()
		if err != nil {
			slog.Error("Failed to fetch students list", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("failed to fetch students list: %v", err.Error())))
			return
		}
		response.WriteJson(w, http.StatusOK, students)
	}
}