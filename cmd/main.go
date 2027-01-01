package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/JackMahfouz/KeyKeeper/cli"
	"github.com/JackMahfouz/KeyKeeper/interpreter"
	"github.com/JackMahfouz/KeyKeeper/store"
)

const (
	version   = "beta"
	developer = "Jack Isaac"
	email     = "jackmahfouz766@gmail.com"
	github    = "https://github.com/JackMahfouz"
)

func main() {
	exec := cli.NewExecutor(interpreter.New(store.NewStore()), os.Stdout)
	if err := shell(os.Stdin, os.Stdout, exec); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// shell prints the banner, then runs one command per line until
// "exit", "quit" or the end of input.
func shell(in io.Reader, out io.Writer, exec *cli.Executor) error {
	fmt.Fprintf(out, "KeyKeeper %s\nDeveloper: %s <%s>\nGitHub: %s\n", version, developer, email, github)
	fmt.Fprintln(out, `Type "exit" or press Ctrl+D to leave.`)

	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "> ")
		if !scanner.Scan() {
			fmt.Fprintln(out)
			return scanner.Err()
		}

		switch line := strings.TrimSpace(scanner.Text()); line {
		case "":
		case "exit", "quit":
			fmt.Fprint(out, "Buye!\n")
			return nil
		default:
			if err := exec.Execute(line); err != nil {
				return err
			}
		}
	}
}
