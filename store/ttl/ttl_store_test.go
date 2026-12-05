package ttl

import (
	"testing"
	"time"
)

func TestTTLStore_GetBeforeExpiry(t *testing.T) {
	s := NewTTLStore(1*time.Millisecond)
	_ = s.Set("k", "v")

	time.Sleep(100 * time.Millisecond)
	got, err := s.Get("k")
	if(err) !=nil || got!="v" {
		t.Fatalf("expected v, got %q %v",got,err)
	}
}

func TestTTLStore_ExpiredKeyEvicted(t *testing.T) {
	s := NewTTLStore(50*time.Millisecond)
	_ = s.Set("k", "v")

	time.Sleep(100 * time.Millisecond)
	
	// _, _ := s.Get("k")
	// if(err) !=nil || got!="v" {
	// 	t.Fatalf("expected v, got %q %v",got,err)
	// }

	if s.Len() != 0 {
		t.Fatalf("Error Key should be evicted")
	}
	
}