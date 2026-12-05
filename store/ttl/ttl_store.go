package ttl

import (
	"fmt"
	"time"
	"github.com/store"
)

type ttlEntry struct {
	value string
	expiresAt time.Time
} // define the i/p type

type TTLStore struct {
	data map[string]ttlEntry
	ttl time.Duration
} // define the Store



func NewTTLStore(ttl time.Duration) *TTLStore {
	return &TTLStore {
		data: make(map[string]ttlEntry),
		ttl: ttl,
	}
}

func (t *TTLStore) Len() (int) {
	return len(t.data)
}

func (t *TTLStore) Keys() []string {
	keys := make([]string, 0, len(t.data))
	for key, entry := range t.data {
		if time.Now().Before(entry.expiresAt) {
			keys = append(keys, key)
		}
	}
	return keys
}

func (t *TTLStore) Delete(key string) {
	delete(t.data, key)
}

func (t *TTLStore) Set(key string, value string ) error {
	if key == "" {
		return store.ErrEmptyKey
	}

	t.data[key] = ttlEntry{
		value: value,
		expiresAt: time.Now().Add(t.ttl),
	}
	return nil
}

func (t *TTLStore) Get(key string) (string,error) {
	if key == "" {
		return "", store.ErrEmptyKey
	}
	entry, ok := t.data[key]

	if !ok || time.Now().After(entry.expiresAt) {
		delete(t.data,key)
		return "", fmt.Errorf("Key Does not exists")
	}
	
	return entry.value, nil

}

