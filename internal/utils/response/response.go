package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

const (
	StatusOk    = "OK"
	StatusError = "Error"
)

// this is specifically for creating json response
func WriteJson(w http.ResponseWriter, status int, data interface{}) error {
	// ḍata is not specifically known so it can it any or empty interface also

	w.Header().Set("Content-Type", "application/json") //for sending json data
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)

}

// this function if for handling input validaton errors using validator
func ValidationError(errs validator.ValidationErrors) Response {
	var errMsgs []string
	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("field %s is required", err.Field()))

		default:
			errMsgs = append(errMsgs, fmt.Sprintf("field %s is invalid", err.Field()))
		}

	}
	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsgs, ","),
	}

}

func GeneralError(err error) Response {
	return Response{
		Status: StatusError,
		Error:  err.Error(),
	}
}
