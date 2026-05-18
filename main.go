package main

import (
	"fmt"
	"os/exec"
	"strings"
)

var expectedResult = `./dir2/list.txt
./dir3/dir4/list.txt
./dir1/summary.txt
empty
hello.sh
list.txt
Всем студентам, привет!
./dir1/summary.txt
./dir2/list.txt
./dir3/dir4/list.txt`

// Function to help compare expected and actual results symbol by symbol
func main() {
	command := exec.Command("./task.sh")

	output, error := command.Output()
	if error != nil {
		fmt.Println("Error while executing:")
		fmt.Println(error)
	}
	strOutput := string(output)
	if strings.Trim(strOutput, " \n") != strings.Trim(expectedResult, " \n") {
		fmt.Println("Wrong output")
		fmt.Println("Expected:")
		fmt.Println(expectedResult)
		fmt.Println("Actual:")
		fmt.Println(strOutput)
	} else {
		fmt.Println("Output is correct")
	}
}
