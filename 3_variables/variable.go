package main

import "fmt"

func main(){
	var name = "Saurav"    // 1st way to declare a variable

	var name1 string = "Saurav Kumar" // 2nd way to declare a vaiable

	name3:= "saurav kumar Sharma" //shorthand way to declare a vaiable

	var name4 string
	name4 = "SKS"

	fmt.Println(name4) // default value of string is empty string
	fmt.Println(name3)
	fmt.Println(name1)
	fmt.Println(name)
}