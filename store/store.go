package store

import "errors"

var ErrEmptyKey = errors.New("Key is Mandatory")
var ErrstoreFull = errors.New("store is full")
var ErrKeyDoesNotExist = errors.New("Key does not exist")

type Storer interface {
	Get(key string) (string, error)
	Set(key string, val string) error
	Keys() []string
	Delete(key string)
	Len() int
}