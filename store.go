package main

import (
	"fmt"
	"slices"
	"errors"
)


var ErrKeyDoesNotExist = errors.New("Key does not exist")
var ErrEmptyKey = errors.New("Key cannot be empty") 
var ErrstoreFull = errors.New("Store at max Capacity")

type Store struct {
	data map[string]string;
	maxSize int
}

func (s *Store) keys() []string {
	keys := make([]string, 0, len(s.data))

	for key := range s.data {
		keys = append(keys, key)
	}
	slices.Sort(keys) // Sort the keys in ascending order

	return keys
}	

func (s *Store) Get(key string) (string, error){ // This is a form a syntactic sugar in Go.
	if(key == ""){
		return "", ErrEmptyKey
	} 
	val, ok := s.data[key]
	if !ok {
		return "",  errors.New("Key does not exists")
	}
	return val, nil
}

func (s *Store) Set(key string, value string) (bool,error) {
	// to be implemented later on
	if(key == "" || value == ""){
		return false, ErrEmptyKey
	}

	_ , exists := s.Get(key) // basically is the key exists it thows no err

	if s.maxSize > 0 && s.Len() >= s.maxSize && exists==nil {
		return false, ErrstoreFull
	}
	s.data[key] = value
	return true, nil
}

func (s *Store) Len() (int) {
	return len(s.data)
}

func (s *Store) Rename(oldkey string, newkey string) (bool,error) {
	val, err := s.Get(oldkey)
	if err!=nil {
		if errors.Is(err, ErrKeyDoesNotExist){
			// write our custom implementation in case of a server
		}
		// fmt.Printf("Key Does not exists")
		return false, errors.New("Key Does not exists")
	} 

	delete(s.data, oldkey)
	
	s.Set(newkey,val)
	
	exists := true
	return exists,nil
}


func (s *Store) Pop(key string) (string){
	val, exists := s.Get(key)

	if exists!=nil {
		fmt.Printf("Key does not exists int the store")
	}

	delete(s.data, key)

	// add verifications by checking the lenght but yeah this should work
	return val
}

func (s *Store) Delete(key string) (bool) {
	if _, exists := s.Get(key); exists!=nil {
		delete(s.data, key)
		return true
	}
	return false
}

func NewStore(maxSize int) *Store {
	return &Store{
		data: make(map[string]string),
		maxSize: maxSize,
	}
}