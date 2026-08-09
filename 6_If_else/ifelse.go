package main

import "fmt"

func main(){
	if age := 20; age < 18 {
		fmt.Println("you are minor")
	} else{
		fmt.Println("you are adult")
	}
}