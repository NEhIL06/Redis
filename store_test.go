package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T){
	store := NewStore(2)
	store.Set("c", "3")
	store.Set("a", "1")
	store.Set("b", "2")


	got := store.keys()
	want := []string{"a","b","c"}
	
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Failed tests as keys are different")
	}

}

func TestKeys_EmptyStore(t *testing.T){
	store :=  NewStore(2)

	// store.Set("c", "3")
	got := store.keys()

	if(len(got) != 0) {
		t.Errorf("Failed tests as keys are not empty %v", got)
	}

	want := []string{}

	if !reflect.DeepEqual(got, want) {
		t. Errorf("Failed tests as keys are not empty")
	}

}


func TestSetGet_RoundTrip(t *testing.T) {
	store := NewStore(2)

	store.Set("key1", "value1")
	got, _ := store.Get("key1")
	want:= "value1"
	
	if( !reflect.DeepEqual(got,want)){
		t.Errorf("Failed tests as values are different got: %v, want: %v", got, want)
	}

	got, _ = store.Get("MissingKey")

	want = ""
	// existsWant = false
	if( !reflect.DeepEqual(got, want) ) {
		t.Errorf("Failed tests as values are different got: %v, want: %v", got, want)
	}

}


  
