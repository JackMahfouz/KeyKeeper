package store

import "errors"

type store struct {
	data map[string]string
}

func NewStore() *store {
	return &store{
		data: make(map[string]string),
	}
}

func (s *store) Push(key string, value string) error {
	if _, exists := s.data[key]; !exists {
		s.data[key] = value
		return nil
	}
	return errors.New("the key already exists")
}

func (s *store) Pop(key string) (string, error) {
	if value, exists := s.data[key]; exists {
		return value, nil
	}
	return "", errors.New("key does not exist")
}

func (s *store) Remove(key string) error {
	if _, exists := s.data[key]; exists {
		delete(s.data, key)
		return nil
	}
	return errors.New("key does not exist")
}

func (s *store) Update(key string, value string) error {
	if _, exists := s.data[key]; exists {
		s.data[key] = value
		return nil
	}
	return errors.New("key does not exist")
}
