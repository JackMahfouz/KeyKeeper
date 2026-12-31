// Package interpreter turns command lines into QL command calls.
package interpreter

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"

	"github.com/JackMahfouz/KeyKeeper/QL"
	"github.com/JackMahfouz/KeyKeeper/libs"
	"github.com/JackMahfouz/KeyKeeper/store"
)

type command struct {
	name string
	args map[string]string
}


// TODO:
// 1- parser
// 2- lookup
// 3- forking
// 4- executing

// ErrUnknownCommand reports a command name that QL does not have.
var ErrUnknownCommand = errors.New("unknown command")

// Interpreter runs commands against one store. It is safe for concurrent
// use, so every front end should share the same one.
type Interpreter struct {
	mu    sync.Mutex // the store's map is not safe for concurrent use
	store *store.Store
}

// New returns an Interpreter that works on st.
func New(st *store.Store) *Interpreter {
	return &Interpreter{store: st}
}

// Interpret parses a command line, looks up the command and runs it.
// The syntax is: name --arg value ...
// for example: push --key jack --value "good programmer"
func (i *Interpreter) Interpret(line string) (libs.Collection, error) {
	cmd, err := parse(line)
	if err != nil {
		return nil, err
	}

	run, ok := QL.Commands[cmd.name]
	if !ok {
		return nil, fmt.Errorf("%w %q", ErrUnknownCommand, cmd.name)
	}

	i.mu.Lock()
	defer i.mu.Unlock()
	return run(i.store, cmd.args)
}

func parse(line string) (command, error) {
	tokens, err := tokenize(line)
	if err != nil {
		return command{}, err
	}
	if len(tokens) == 0 {
		return command{}, errors.New("empty command")
	}

	cmd := command{name: tokens[0], args: map[string]string{}}
	for rest := tokens[1:]; len(rest) > 0; rest = rest[2:] {
		name, isFlag := strings.CutPrefix(rest[0], "--")
		if !isFlag || name == "" {
			return command{}, fmt.Errorf("expected --name, got %q", rest[0])
		}
		if len(rest) < 2 {
			return command{}, fmt.Errorf("--%s needs a value", name)
		}
		if _, repeated := cmd.args[name]; repeated {
			return command{}, fmt.Errorf("--%s given twice", name)
		}
		cmd.args[name] = rest[1]
	}
	return cmd, nil
}

// tokenize splits on spaces, keeping "double quoted" text together.
func tokenize(line string) ([]string, error) {
	var tokens []string
	var current strings.Builder
	inQuotes, started := false, false

	for _, r := range line {
		switch {
		case r == '"':
			inQuotes = !inQuotes
			started = true
		case unicode.IsSpace(r) && !inQuotes:
			if started {
				tokens = append(tokens, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}

	if inQuotes {
		return nil, errors.New("missing closing quote")
	}
	if started {
		tokens = append(tokens, current.String())
	}
	return tokens, nil
}
