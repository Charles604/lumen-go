package main

import "testing"

func TestSoma(t *testing.T) {
	resultado := soma(8, 5)
	esperado := 13

	if resultado != esperado {
		t.Fatalf("soma(8, 5) = %d; esperado %d", resultado, esperado)
	}
}

func TestMultiplicacao(t *testing.T) {
	resultado := multiplicacao(6, 7)
	esperado := 42

	if resultado != esperado {
		t.Fatalf("multiplicacao(6, 7) = %d; esperado %d", resultado, esperado)
	}
}
