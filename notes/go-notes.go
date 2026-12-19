/// was used to learn go lang. Has some basic examples to help me code.

package main

import (
	"fmt"
)

func test(a int, b int) int {
	return a * b
}

// what starts with capital letter can be used from other files, the ones that stat with lowercase can only be used in the same file.

type Identifier struct {
	Name    string
	Surname string
	Age     int
}

func isValidT(id Identifier) bool {
	id.Age = 30
	return true
}

func main() {
	//here is the code.
	fmt.Println("Hello, world!")

	var name string = "John Doe" // var - variable | name - name of the variable | string - variable type
	fmt.Println("The string variable is:", name)

	name2 := "Jane Doe" // short stuff with automatic type

	fmt.Println("The string 2 variable is:", name2)

	iv := isValidT(Identifier{Name: "John", Surname: "Doe", Age: 30})
	fmt.Println("test", iv)

	a := 5
	b := 10

	buildedString := fmt.Sprintf("Result of %d and %d is %d", a, b, test(a, b))
	fmt.Println(buildedString)

	condition := false

	if condition {
		fmt.Println("I am running")

	} else {
		fmt.Println("COndition was set to false.")
	}

	caseTest := 3
	var strTest string = "This was an error!"

	switch caseTest {
	case 1:
		fmt.Println("caseTest was set to 1")
	case 2:
		fmt.Println("caseTest was set to 2")
	default:
		fmt.Printf("casetest was %d. %s", caseTest, strTest)

	}
}
