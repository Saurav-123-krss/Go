package main

import "fmt"

// while loop is not inside in go lang but we can use for loop as while loop

func main(){
	
	// 1. => While loop

	// i := 1
	// for i <10{
	// 	fmt.Println(i)
	// 	i++
	// }

	// 2. => infinite loop
	// for{
	// 	fmt.Println("infinite loop")
	// }

	// 3. => Classic for loop

	// for i:=1; i<=10; i++{
	// 	fmt.Println(i)
	// }

	// 4. => for loop with break and continue statement

	// for i:=1; i<=10; i++{
	// 	if i==5{
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// 5. => for loop range keyword..

	// names := []string{"saurav", "kumar", "sharma"}
	// for index, name := range names{
	// 	fmt.Println(index, name)
	// }

	for i := range 11{
		fmt.Println(i)
	}
}
