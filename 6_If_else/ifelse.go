package main

import "fmt"

func main(){
	if age := 20; age < 18 {
		fmt.Println("you are minor")
	} else if age >= 18{
		fmt.Println("you are adult")
	} else {
		fmt.Println("you are senior citizen")
	}
	
}