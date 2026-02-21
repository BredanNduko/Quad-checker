package main

import (
	"fmt"
	"io/ioutil"
	"os"
	
)

func main() {

	//read everything from standard input
	input, _ := ioutil.ReadAll(os.Stdin)

	//Get width and hieght
	width, height := getSize(string(input))

	//if invalid size
	if width == 0 || hieght == 0 {
		fmt.Println("Not a quad function")
	}
}
