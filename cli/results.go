package cli

//TODO:
// 1- output printer


import (
	"fmt"
	"io"

	"github.com/JackMahfouz/KeyKeeper/libs"
)

// PrintResult writes the outcome of a command to out: the error if there is
// one, otherwise each pair on its own line, or OK when there is no collection.
// The returned error reports a failed write.
func PrintResult(out io.Writer, result libs.Collection, err error) error {
	if err != nil {
		_, writeErr := fmt.Fprintf(out, "error: %v\n", err)
		return writeErr
	}
	if result == nil {
		_, writeErr := fmt.Fprintln(out, "OK")
		return writeErr
	}

	var writeErr error
	result.Each(func(key string, value string) {
		if writeErr == nil {
			_, writeErr = fmt.Fprintf(out, "%s: %s\n", key, value)
		}
	})
	return writeErr
}
