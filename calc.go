package main

import (
	"fmt"
)

func main() {
	var a, b float64
	var op string

	fmt.Print("Введите первое число: ")
	fmt.Scan(&a)

	fmt.Print("Введите оператор (+, -, *, /): ")
	fmt.Scan(&op)

	fmt.Print("Введите второе число: ")
	fmt.Scan(&b)

	if op == "+" {
		fmt.Printf("Результат: %.2f\n", a+b)
	} else if op == "-" {
		fmt.Printf("Результат: %.2f\n", a-b)
	} else if op == "*" {
		fmt.Printf("Результат: %.2f\n", a*b)
	} else if op == "/" {
		if b != 0 {
			fmt.Printf("Результат: %.2f\n", a/b)
		} else {
			fmt.Println("Ошибка: деление на ноль!")
		}
	} else {
		fmt.Println("Неизвестный оператор!")
	}
}
