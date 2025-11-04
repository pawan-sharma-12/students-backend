package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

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