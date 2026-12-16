package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
	"github.com/yaapolinari/f1-lap-times/analyzer"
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
	session, err := analyzer.NewLapSession(driver, values)
	if err != nil {
		fmt.Println("Помилка аналізу:", err)
		return
	}
	s := analyzer.Analyze(session)
	fmt.Printf("Мінімум: %d мс, максимум: %d мс, середнє: %.2f мс\n", s.Min, s.Max, s.Average)
	for i, n := range s.Categories {
		fmt.Printf("%s: %d\n", analyzer.Category(i), n)
	}
	for _, r := range s.Repeats {
		fmt.Printf("Повтор %d мс: %d рази\n", r.Value, r.Count)
	}
}
