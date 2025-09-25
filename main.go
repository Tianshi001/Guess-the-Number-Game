package main

import (
	"bufio"
	"fmt"
	"os"
)

const prompt = "and don't type your number in, just press ENTER when ready."

func main() {
	//one way _ declare, then assign (two steps)
	var firstNumber = 2
	var secondNumber = 5
	var substraction = 7
	var answer int

	reader := bufio.NewReader(os.Stdin)

	// display a welcome/instructions
	fmt.Println("Guess the Number Game")
	fmt.Println("_____________________")
	fmt.Println("")

	fmt.Println("Think of a number between 1 and 10 ", prompt)
	reader.ReadString('\n')

	// take them through the game
	fmt.Println("Multiplay your number by", firstNumber, prompt)
	reader.ReadString('\n')

	fmt.Println("Now multiply the result by", secondNumber, prompt)
	reader.ReadString('\n')

	fmt.Println("Divide the result by the number you originally thought of", prompt)
	reader.ReadString('\n')

	fmt.Println("Now substract", substraction, prompt)
	reader.ReadString('\n')

	// give them the answer
	answer = firstNumber*secondNumber - substraction
	fmt.Println("The answer is", answer)
}
