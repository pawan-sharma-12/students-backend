package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct{
	Status string `json:"status"`
	Error string `json:"error,omitempty"`
}
const  (
	StatusOK = "OK"
	StatusError = "Error"

)
func WriteJson (w http.ResponseWriter, status int, data interface{}) error{
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	return encoder.Encode(data)
}

func GeneralError (err error) Response{
	return Response{
		Status: StatusError,
		Error: err.Error(),
	}
}

func ValidationErrors (err validator.ValidationErrors) Response{
	var errMsgs []string
	for _, fieldErr := range err {
		switch fieldErr.ActualTag() {
			case "required":
				errMsgs = append(errMsgs, fmt.Sprintf("The %s field is required", fieldErr.Field()))
			default :
			errMsgs = append(errMsgs, fmt.Sprintf("The %s field is invalid", fieldErr.Field()))
		}
	}
	return Response{
		Status : StatusError,
		Error : strings.Join(errMsgs , ", "),
	}
}