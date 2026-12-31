package store

import "errors"

type Store struct {
	data map[string]string
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Push(key string, value string) error {
	if _, exists := s.data[key]; !exists {
		s.data[key] = value
		return nil
	}
	return errors.New("the key already exists")
}

func (s *Store) Pop(key string) (string, error) {
	if value, exists := s.data[key]; exists {
		return value, nil
	}
	return "", errors.New("key does not exist")
}

func (s *Store) Remove(key string) error {
	if _, exists := s.data[key]; exists {
		delete(s.data, key)
		return nil
	}
	return errors.New("key does not exist")
}

func (s *Store) Update(key string, value string) error {
	if _, exists := s.data[key]; exists {
		s.data[key] = value
		return nil
	}
	return errors.New("key does not exist")
}
