package helper

import (
	"encoding/json"
	"net/http"
)

func OkResponse(w http.ResponseWriter, data *map[string]interface{}) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "OK",
		"statusCode": http.StatusOK,
		"data":       data,
	})
}

func NotFoundRecordResponse(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":      "Nenhum regstro encontrado",
		"statusCode": http.StatusNotFound,
	})
}

func GenericErrorResponse(w http.ResponseWriter, err error) {
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": err.Error(),
	})
}

func CreatedRecordResponse(w http.ResponseWriter) {
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "Created",
		"statusCode": http.StatusCreated,
	})
}

func NoContentResponse(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
