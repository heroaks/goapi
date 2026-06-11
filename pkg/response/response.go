package response

import (
	"encoding/json"
	"net/http"
)

type envelope struct {
	Success bool      `json:"success"`
	Message string    `json:"message,omitempty"`
	Data    any       `json:"data,omitempty"`
	Meta    any       `json:"meta,omitempty"`
	Error   *apiError `json:"error,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func JSON(w http.ResponseWriter, status int, message string, data any) {
	write(w, status, envelope{Success: status < 400, Message: message, Data: data})
}

func Paginated(w http.ResponseWriter, status int, message string, data any, meta any) {
	write(w, status, envelope{Success: status < 400, Message: message, Data: data, Meta: meta})
}

func Error(w http.ResponseWriter, status int, code, message string) {
	write(w, status, envelope{Success: false, Error: &apiError{Code: code, Message: message}})
}

func write(w http.ResponseWriter, status int, payload envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
