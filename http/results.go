package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/JackMahfouz/KeyKeeper/interpreter"
	"github.com/JackMahfouz/KeyKeeper/libs"
)

// writeResult maps the outcome of a command to a response: an error status
// if it failed, 204 if there is no collection, otherwise 200 with the pairs.
func writeResult(w http.ResponseWriter, result libs.Collection, err error) {
	if err != nil {
		writeError(w, errorStatus(err), err.Error())
		return
	}
	if result == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	data, err := result.ToJSON()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data)
}

// errorStatus picks the status code for a command error.
func errorStatus(err error) int {
	if errors.Is(err, interpreter.ErrUnknownCommand) {
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}

func writeError(w http.ResponseWriter, status int, message string) {
	// Marshalling a map of strings cannot fail.
	data, _ := json.Marshal(map[string]string{"error": message})
	writeJSON(w, status, data)
}

func writeJSON(w http.ResponseWriter, status int, data []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}
