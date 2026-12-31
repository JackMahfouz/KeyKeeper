package cli

import (
	"io"

	"github.com/JackMahfouz/KeyKeeper/interpreter"
)

// Executor runs command lines and prints their results.
type Executor struct {
	interpreter *interpreter.Interpreter
	out         io.Writer
}

// NewExecutor returns an Executor that runs commands on in and prints to out.
func NewExecutor(in *interpreter.Interpreter, out io.Writer) *Executor {
	return &Executor{interpreter: in, out: out}
}

// Execute runs one command line and prints the result or the command's error.
// The returned error reports a failed write.
func (e *Executor) Execute(line string) error {
	result, err := e.interpreter.Interpret(line)
	return PrintResult(e.out, result, err)
}
