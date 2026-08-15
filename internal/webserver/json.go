package webserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576) // 1 MB

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(dst)
	if err != nil {
		var syntaxErr *json.SyntaxError
		var unmarshalTypeErr *json.UnmarshalTypeError
		var invalidUnmarshalErr *json.InvalidUnmarshalError
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("Body contains badly-formed JSON (at position %d)", syntaxErr.Offset) //nolint:staticcheck

		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("Body contains badly-formed JSON") //nolint:staticcheck

		case errors.As(err, &unmarshalTypeErr):
			if unmarshalTypeErr.Field != "" {
				return fmt.Errorf("Body contains incorrect JSON type for field %q", unmarshalTypeErr.Field) //nolint:staticcheck
			}
			return fmt.Errorf("Body contains incorrect JSON type (at position %d)", unmarshalTypeErr.Offset) //nolint:staticcheck

		case errors.Is(err, io.EOF):
			return errors.New("Body must not be empty") //nolint:staticcheck

		case strings.HasPrefix(err.Error(), "json: unknown field "):
			fieldName := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return fmt.Errorf("Body contains unknown key %s", fieldName) //nolint:staticcheck

		case errors.As(err, &maxBytesErr):
			return fmt.Errorf("Body must not be larger than %d bytes", maxBytesErr.Limit) //nolint:staticcheck

		case errors.As(err, &invalidUnmarshalErr):
			panic(err)

		default:
			return err
		}
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

type jsonErrors struct {
	Fields map[string][]string `json:"fields,omitempty"`
	Params map[string][]string `json:"params,omitempty"`
}

type errorResponse struct {
	Message string         `json:"message"`
	Errors  *jsonErrors    `json:"errors,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
}

func badRequest(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, errorResponse{Message: err.Error()})
}

func validationError(w http.ResponseWriter, v *validator) {
	writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
		Message: "Validation error",
		Errors: &jsonErrors{
			Fields: v.FieldErrors,
			Params: v.ParamErrors,
		},
	})
}

func serverError(w http.ResponseWriter) {
	writeJSON(w, http.StatusInternalServerError, errorResponse{Message: "Server error"})
}
