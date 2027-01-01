// Package http exposes the QL commands over REST.
package http

import (
	"io"
	"net/http"

	"github.com/JackMahfouz/KeyKeeper/interpreter"
)

const maxBodyBytes = 1 << 20

// Controller serves commands through an interpreter.
type Controller struct {
	interpreter *interpreter.Interpreter
}

// NewController returns a Controller that runs commands on in.
func NewController(in *interpreter.Interpreter) *Controller {
	return &Controller{interpreter: in}
}

// Routes returns the handler for all endpoints.
func (c *Controller) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /commands", c.runCommand)
	return mux
}

// runCommand runs the command line sent as the request body.
func (c *Controller) runCommand(w http.ResponseWriter, r *http.Request) {
	line, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read the body")
		return
	}

	result, err := c.interpreter.Interpret(string(line))
	writeResult(w, result, err)
}
