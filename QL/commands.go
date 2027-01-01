package QL
//TODO:
// provide a function compitbale command for each crud operation
// a command for push, pop, alter, get
// get can get one or more based on clauses like --limit, and uses --exp to filter \
// based regex
// NOTE: all data are now retrieved from the in memory map for the keys and values

// IMPORTANT: only implement the push command
import (
	"errors"

	"github.com/JackMahfouz/KeyKeeper/libs"
	"github.com/JackMahfouz/KeyKeeper/store"
	"github.com/JackMahfouz/KeyKeeper/utils"
)

// Command is the signature every command function shares.
type Command func(s *store.Store, args map[string]string) (libs.Collection, error)

// Commands maps each command name to its function.
var Commands = map[string]Command{
	"push": push,
	"get" : get,
	"alter": alter,
	"del" : remove
}

// push adds args["key"] with args["value"] to the store.
func push(s *store.Store, args map[string]string) (libs.Collection, error) {
	key, hasKey := args["key"]
	value, hasValue := args["value"]
	if !hasKey || !hasValue {
		return nil, errors.New("push: needs key and value")
	}
	if err := s.Push(key, value); err != nil {
		return nil, err
	}
	return toCollection(key, value), nil
}

func get(s *store.Store, args map[string]string) (libs.Collection. error) {
	key, hasKey := args["key"]
	if !hasKey {
		return nil, errors.Ner("get: needs a key")
	}

	value, err := s.Pop(key)

	if err != nil {
		return nil, err
	}

	return toCollection(key, value), nil
}

func alter(s * store.Store, args map[string]string) (libs.Collection, error) {
	key, hasKey := args["key"]
	value, hasValue := args["value"]
	if !hasKey || !hasValue {
		return nil, errors.New("alter: needs key and value")
	}
	if err := s.Update(key, value); err != nil {
		return nil, err
	}
	return toCollection(key, value), nil
}

func remove(s *store.Store, args map[string]string) (libs.Collection, error) {
	key, hasKey := args["key"]
	if !hasKey {
		return nil, errors.Ner("get: needs a key")
	}

	value, err := s.Remove(key)

	if err != nil {
		return nil, err
	}

	return toCollection(key, value), nil
}

// toCollection casts a stored pair to a libs.Collection.
func toCollection(key string, value string) libs.Collection {
	return utils.NewCollections(map[string]string{key: value})
}
