package kv

import (
	"fmt"
	"slices"

	"github.com/store"
)

type Store struct {
	data map[string]string;
	maxSize int
}

func (s *Store) keys() []string {
	return s.Keys()
}

func (s *Store) Keys() []string {
	keys := make([]string, 0, len(s.data))

	for key := range s.data {
		keys = append(keys, key)
	}
	slices.Sort(keys) // Sort the keys in ascending order

	return keys
}	

func (s *Store) Get(key string) (string, error){ // This is a form a syntactic sugar in Go.
	if(key == ""){
		return "", store.ErrEmptyKey
	} 
	val, ok := s.data[key]
	if !ok {
		return "", store.ErrKeyDoesNotExist
	}
	return val, nil
}

func (s *Store) Set(key string, value string) error {
	if key == "" || value == "" {
		return store.ErrEmptyKey
	}

	_, err := s.Get(key)
	if s.maxSize > 0 && s.Len() >= s.maxSize && err == store.ErrKeyDoesNotExist {
		return store.ErrstoreFull
	}

	s.data[key] = value
	return nil
}

func (s *Store) Len() int {
	return len(s.data)
}

func (s *Store) Rename(oldkey string, newkey string) (bool, error) {
	val, err := s.Get(oldkey)
	if err != nil {
		return false, err
	}

	delete(s.data, oldkey)
	if err := s.Set(newkey, val); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) Pop(key string) string {
	val, err := s.Get(key)
	if err != nil {
		fmt.Printf("Key does not exist in the store")
		return ""
	}

	delete(s.data, key)
	return val
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func NewStore(maxSize int) *Store {
	return &Store{
		data: make(map[string]string),
		maxSize: maxSize,
	}
}