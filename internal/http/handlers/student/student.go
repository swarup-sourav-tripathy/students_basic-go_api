package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/swarup-sourav-tripathy/students-api/internal/types"
	"github.com/swarup-sourav-tripathy/students-api/internal/utils/response"
)

func New() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// response.GeneralError(fmt.Errorf("empty body")) //custom error message

		// request validation
		if err := validator.New().Struct(student); err != nil {
			validateErrors := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidatonError(validateErrors))
			return 
		}

		slog.Info("creating a astudent")

		response.WriteJson(w, http.StatusCreated, map[string] string{"sucess":"ok"})

		w.Write([]byte("welcome!!"))
	}
}