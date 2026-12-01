package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PavloKytsiuk/wind-speed/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/wind"
)

const (
	appName    = "wind-speed"
	appVersion = "1.0.0"
	variantStr = "Варіант  №3: Аналіз швидкості вітру (км/год)"

	exitSuccess      = 0
	exitRuntimeError = 1
	exitUsageError   = 2
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка: не вказано підкоманду. Використовуйте: analyze, help або version.")
		printHelp(os.Stderr)
		return exitUsageError
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:])
	case "help", "-h", "--help":
		printHelp(os.Stdout)
		return exitSuccess
	case "version", "-v", "--version":
		fmt.Fprintf(os.Stdout, "%s версія %s\n", appName, appVersion)
		return exitSuccess
	default:
		fmt.Fprintf(os.Stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printHelp(os.Stderr)
		return exitUsageError
	}
}

func runAnalyze(args []string) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var count int
	var subject string
	var seed int64

	fs.IntVar(&count, "count", 0, "Кількість вимірювань швидкості вітру (від 5 до 100, обов'язковий)")
	fs.StringVar(&subject, "subject", "", "Назва міста  (до 100 символів, обов'язковий)")
	fs.Int64Var(&seed, "seed", 0, "Початкове значення генератора випадкових чисел (необов'язковий)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printAnalyzeHelp(os.Stdout)
			return exitSuccess
		}
		fmt.Fprintf(os.Stderr, "Помилка розбору прапорців: %v\n", err)
		printAnalyzeHelp(os.Stderr)
		return exitUsageError
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		return exitUsageError
	}

	providedFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		providedFlags[f.Name] = true
	})

	if !providedFlags["count"] {
		fmt.Fprintln(os.Stderr, "Помилка: обов'язковий прапорець --count не вказано.")
		return exitUsageError
	}
	if count < analyzer.MinCount || count > analyzer.MaxCount {
		fmt.Fprintf(os.Stderr, "Помилка: --count повинен бути в межах від %d до %d (отримано %d).\n",
			analyzer.MinCount, analyzer.MaxCount, count)
		return exitUsageError
	}

	if !providedFlags["subject"] {
		fmt.Fprintln(os.Stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
		return exitUsageError
	}
	trimmedSubject := strings.TrimSpace(subject)
	if trimmedSubject == "" {
		fmt.Fprintln(os.Stderr, "Помилка: значення --subject не може бути порожнім.")
		return exitUsageError
	}
	if len([]rune(trimmedSubject)) > analyzer.MaxCityLength {
		fmt.Fprintf(os.Stderr, "Помилка: довжина --subject не повинна перевищувати %d символів.\n", analyzer.MaxCityLength)
		return exitUsageError
	}

	var (
		windSpeed []float64
		err       error
	)
	if providedFlags["seed"] {
		windSpeed, err = wind.GenerateWithSeed(count, trimmedSubject, seed)
	} else {
		windSpeed, err = wind.Generate(count, trimmedSubject)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка генератора даних: %v\n", err)
		return exitRuntimeError
	}
	series, err := analyzer.NewWindSeries(trimmedSubject, windSpeed)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка аналізу даних: %v\n", err)
		return exitRuntimeError
	}

	report := series.Analyze()
	printReport(os.Stdout, report, series.Speeds())
	return exitSuccess
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — консольна утиліта для статистичного аналізу швидкості вітру\n", appName)
	fmt.Fprintf(w, "%s\n\n", variantStr)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s <підкоманда> [прапорці]\n\n", appName)
	fmt.Fprintln(w, "Доступні підкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати серію вимірювань швидкості вітру")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
	fmt.Fprintln(w, "\nПриклад запуску:")
	fmt.Fprintf(w, "  %s analyze --count 15 --subject \"Вінниця\" --seed 42\n", appName)
}

func printAnalyzeHelp(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s analyze --count <5..100> --subject <місто> [--seed <число>]\n\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --count int       Кількість вимірювань від 5 до 100 (обов'язковий)")
	fmt.Fprintln(w, "  --subject string  Назва міста, не порожня, до 100 символів (обов'язковий)")
	fmt.Fprintln(w, "  --seed int        Зерно генератора для відтворюваності результатів (необов'язковий)")
}

func printReport(w io.Writer, report analyzer.WindReport, speeds []float64) {
	fmt.Fprintf(w, "Мінімум: %.2f км/год\n", report.Min)
	fmt.Fprintf(w, "Максимум: %.2f км/год\n", report.Max)
	fmt.Fprintf(w, "Сума: %.2f км/год\n", report.Sum)
	fmt.Fprintf(w, "Середнє: %.2f км/год\n", report.Average)
	fmt.Fprintf(w, "Місто: %s\n", report.City)
	fmt.Fprintf(w, "Отриманий зріз швидкостей (км/год): %v\n\n", speeds)

	fmt.Fprintln(w, "Категорії швидкості вітру:")
	for _, cat := range report.Categories {
		fmt.Fprintf(w, "- %s (%s): %d\n", cat.Name, cat.RangeLabel, cat.Count)
	}

	fmt.Fprintln(w, "\nПовтори:")
	if len(report.Repeats) == 0 {
		fmt.Fprintln(w, "Повторів не знайдено.")
		return
	}
	for _, rep := range report.Repeats {
		fmt.Fprintf(w, "Значення %.2f зустрічається %d разів\n", rep.Value, rep.Count)
	}
}
