package main

import(
	"fmt"
)


func main() {

	s := NewStore()

	s.Set("name", "John Doe")
	val,exists := s.Get("name")
	if(exists!=nil){
		fmt.Printf("Value for key 'name' is: %s\n", val)
	}
	s.Get("name")
	s.Delete("name")
	
	fmt.Printf("Go KV Store\n")
}