package main

import (
	"fmt"
	"os"
	"strings"
    "piscine/asciiart"  
	
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("no enough args")
		return
	}
	inputText := os.Args[1]
    font:=os.Args[2]
	if inputText == "" {
		return
	}

	for _, r := range inputText {
		if !(r >= 32 && r <= 126) {
			fmt.Println("Input Non validee : les caracteres doivent etre en Ascii 32-126")
			return
		}
	}

	if strings.ReplaceAll(inputText, "\\n", "") == "" {
		inputText = inputText[2:]
	}
	result := asciiart.ApplyingFont(inputText,font)
	fmt.Print(result)
}
