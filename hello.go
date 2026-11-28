package main

import "fmt"

func main() {
    fmt.Println("Hello World!")
	loop()
}

func loop() {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Print("[]")
		}
		fmt.Print("\n")
	}
}
