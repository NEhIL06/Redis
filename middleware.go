package main

import (
	"log"
	"os"

	"github.com/store"
)

type loggingMiddleware struct {
	inner  store.Storer
	logger *log.Logger
}


func NewLoggingMiddleware(inner store.Storer) *loggingMiddleware {
	return &loggingMiddleware{
		inner:  inner,
		logger: log.New(os.Stdout, "[log] ", log.Ltime|log.Lmicroseconds),
	}
}

func (l *loggingMiddleware) Set(key string, val string) error {
	l.logger.Printf("SET %q", key)
	return l.inner.Set(key, val)
}

func (l *loggingMiddleware) Get(key string) (string, error) {
	l.logger.Printf("GET %q", key)

	val, err := l.inner.Get(key)

	if err != nil {
		l.logger.Printf("GET %q -> miss (%v)", key, err)
	} else {
		l.logger.Printf("GET %q -> hit", key)
	}

	return val, err
}

func (l *loggingMiddleware) Keys() []string {
	l.logger.Print("KEYS")
	return l.inner.Keys()
}

func (l *loggingMiddleware) Len() int {
	l.logger.Print("LEN")
	return l.inner.Len()
}

func (l *loggingMiddleware) Delete(key string) {
	l.logger.Printf("DELETE %q", key)
	l.inner.Delete(key)
}
