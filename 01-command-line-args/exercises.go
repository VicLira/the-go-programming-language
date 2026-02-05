package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {

	// ============================================================
	// 1.1 – Printar os argumentos da linha de comando
	// ============================================================
	fmt.Println("============================================================")
	fmt.Println("1.1-EXERCISE")
	fmt.Println("============================================================")

	fmt.Println(strings.Join(os.Args, " "))

	// ============================================================
	// 1.2 – Printar índice + argumento
	// ============================================================
	fmt.Println("\n============================================================")
	fmt.Println("1.2-EXERCISE")
	fmt.Println("============================================================")

	s, sep := "", ""
	for idx, arg := range os.Args[1:] {
		sep = " "
		s += fmt.Sprintf("%d%s%s\n", idx, sep, arg)
	}
	fmt.Print(s)

	// ============================================================
	// 1.3 – Medição de tempo das abordagens anteriores
	// ============================================================
	fmt.Println("\n============================================================")
	fmt.Println("1.3-EXERCISE")
	fmt.Println("============================================================")

	// ---- Medindo o exercício 1.1 ----
	start := time.Now()
	fmt.Println(strings.Join(os.Args, " "))
	elapsed := time.Since(start)
	fmt.Printf("Tempo 1.1-EXERCISE: %v\n\n", elapsed)

	// ---- Medindo o exercício 1.2 ----
	start = time.Now()
	for idx, arg := range os.Args[1:] {
		sep = " "
		s += fmt.Sprintf("%d%s%s\n", idx, sep, arg)
	}
	fmt.Print(s)
	elapsed = time.Since(start)
	fmt.Printf("Tempo 1.2-EXERCISE: %v\n", elapsed)
}
