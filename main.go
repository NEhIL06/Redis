package main

import (
	"encoding/base64"
	"fmt"
	// "github.com/store/ttl"
	"github.com/store/kv"
	"github.com/store"
)



func main() {
	// tiers := map[string]int{"free": 2, "Pro": 10, "Max": 100}
	 
	s := CreateStore()
	

	encrupted, err := SetKeyWithEncryption(s, "a", "This shit's about be encrypted")

	if err != nil {
		fmt.Println(err)
		return
	}
	
	fmt.Println(encrupted)
}

func CreateStore() store.Storer{
	plain := kv.NewStore(20)
	logger := NewLoggingMiddleware(plain)
	metrics := NewMetricsMiddeware(logger)
	metrics.Report()
	return metrics
}

func SetKeyWithEncryption(store store.Storer, key,val string) (string, error) {
	encoded :=  base64.StdEncoding.EncodeToString([]byte(val))

	if err := store.Set(key,encoded); err!=nil {
		return "", err
	}
	store.Len()
	store.Get("key")

	return store.Get(key)
}