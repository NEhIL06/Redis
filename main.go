package main

import(
	"fmt"
)


func main() {
	// tiers := map[string]int{"free": 2, "Pro": 10, "Max": 100}
	 
	s := NewStore(2)

	s.Set("name", "John Doe")
	val,exists := s.Get("name")
	if(exists!=nil){
		fmt.Printf("Value for key 'name' is: %s\n", val)
	}
	s.Get("name")
	s.Delete("name")
	
	fmt.Printf("Go KV Store\n")


	
}