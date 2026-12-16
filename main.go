package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введіть кількість кіл (від 5 до 100): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	count, err := strconv.Atoi(input)
	if err != nil || count < 5 || count > 100 {
		fmt.Println("Помилка: кількість кіл має бути від 5 до 100.")
		return
	}

	fmt.Print("Введіть ім'я пілота: ")
	driver, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Помилка введення пілота:", err)
		return
	}

	driver = strings.TrimSpace(driver)

	if driver == "" {
		fmt.Println("Помилка: ім'я пілота не може бути порожнім.")
		return
	}

	values, err := f1laps.Generate(count, driver)
	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}

	fmt.Println("\nПілот:", driver)
	fmt.Println("\nЧаси кіл (с):")
	for _, v := range values {
		fmt.Printf(" %.3f c", float64(v)/1000.0)
	}
	fmt.Println()
	// Знаходимо найшвидше та найповільніше кола з їхніми номерами
	if len(values) > 0 {
		fastest := values[0]
		fastestLap := 1
		slowest := values[0]
		slowestLap := 1

		for i, v := range values {
			if v < fastest {
				fastest = v
				fastestLap = i + 1 // +1, бо індексація в Go починається з 0
			}
			if v > slowest {
				slowest = v
				slowestLap = i + 1
			}
		}

		fmt.Printf("Найшвидше коло: №%d (%d мс)\n", fastestLap, fastest)
		fmt.Printf("Найповільніше коло: №%d (%d мс)\n", slowestLap, slowest)
	}
}
