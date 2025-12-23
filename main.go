package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 1 {
		handStr := args[0]
		hand, err := ParseHand(handStr)
		if err != nil {
			fmt.Printf("Error parsing Hand 1: %v\n", err)
			os.Exit(1)
		}

		result := hand.Evaluate()
		fmt.Println(result.Value) // Will print string representation

	} else if len(args) == 2 {
		handStr1 := args[0]
		handStr2 := args[1]

		hand1, err := ParseHand(handStr1)
		if err != nil {
			fmt.Printf("Error parsing Hand 1: %v\n", err)
			os.Exit(1)
		}

		hand2, err := ParseHand(handStr2)
		if err != nil {
			fmt.Printf("Error parsing Hand 2: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Hand 1: %s (%s)\n", hand1, hand1.Evaluate().Value)
		fmt.Printf("Hand 2: %s (%s)\n", hand2, hand2.Evaluate().Value)

		result := hand1.Compare(hand2)
		if result == 1 {
			fmt.Println("Result: Hand 1 wins.")
		} else if result == -1 {
			fmt.Println("Result: Hand 2 wins.")
		} else {
			fmt.Println("Result: Tie.")
		}
	} else {
		fmt.Println("Usage: main <hand1> [hand2]")
	}
}
