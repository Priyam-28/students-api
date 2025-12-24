package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/Priyam-28/students-api/internal/storage"
	"github.com/Priyam-28/students-api/internal/types"
	"github.com/Priyam-28/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		slog.Info("Creating a student")
		var student types.Student
		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, err.Error()) //-> implement custom message usig response message
			return
		}

		// w.Write(([]byte("welcome to students api")))
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, err.Error())
		}

		// request validation
		if err := validator.New().Struct(student); err != nil {
			// type cast ot convert into slide
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))

			return
		}

		lastId, err := storage.CreateStudent(
			student.Name, student.Email, student.Age,
		)

		slog.Info("User created sucessfully", slog.String("userid", fmt.Sprint(lastId)))

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}

}
