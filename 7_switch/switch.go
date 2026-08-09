package main

import "time"
import "fmt"

func main(){

	             // switch statement is used to select one of many code blocks to be executed.
	             // Simple switch statement

	// i := 5
	// switch i {
	// case 1:
	// 	fmt.Println("one")
	// case 2:
	// 	fmt.Println("two")
	// case 3:
	// 	fmt.Println("three")
	// case 5:
	// 	fmt.Println("five")
	// }

	                                  //function with switch statement

	// whoAmI := func(i interface{}){
	// 	switch t := i.(type){
	// 	case int:
	// 		fmt.Println("It's an interger")

	// 	case string:
	// 		fmt.Println("It's an string")

	// 	case bool:
	// 		fmt.Println("It's an boolean")

	// 	 default:
	// 		fmt.Println("Other", t)
	// 	}

	// }
	// whoAmI()

	                      // Multiple condition switch statement

	switch time.Now().Weekday(){
	case time.Saturday, time.Sunday:
		fmt.Println("It's weekend")

	default:
		fmt.Println("It's a weekday")
	}
}