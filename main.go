package main

import "fmt"

func soma(a int, b int) int {
	return a + b
}

func multiplicacao(a int, b int) int {
	return a * b
}

func main() {
	fmt.Println("Projeto Go moderno do Charles")
	fmt.Println("Soma:", soma(8, 5))
	fmt.Println("Multiplicacao:", multiplicacao(6, 7))
}
