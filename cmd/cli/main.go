package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"skill_executor/internal/executor"
	"skill_executor/internal/noteskill"
	"skill_executor/internal/storage"
)

func main() {
	storage := storage.NewMemoryStorage()
	noteSkill := noteskill.Default(storage)

	ex := executor.New()
	ex.Register(noteSkill)

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("> ")
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			fmt.Print("> ")
			continue
		}
		args := parseArgs(line)

		if len(args) < 2 {
			fmt.Println("not enough arguments")
			fmt.Print("> ")
			continue
		}

		res, err := ex.Run(args[0], args[1], args[2:])
		if err != nil {
			fmt.Printf("%v\n", err)
			fmt.Print("> ")
			continue
		}

		fmt.Println(doRes(res))
		fmt.Print("> ")
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("%v", err)
	}
}

func parseArgs(line string) []string {
	var args []string
	var current strings.Builder
	inQuotes := false
	started := false

	flush := func() {
		if started {
			args = append(args, current.String())
			current.Reset()
			started = false
		}
	}

	for _, r := range line {
		switch {
		case r == '"':
			inQuotes = !inQuotes
			started = true

		case r == ' ' && !inQuotes:
			flush()

		default:
			current.WriteRune(r)
			started = true
		}
	}

	flush()

	return args
}

func doRes(res executor.Response) string {
	rows := make([]string, 0)
	switch r := res.(type) {
	case executor.DetailResponse:
		for _, f := range r.Fields {
			rows = append(rows, fmt.Sprintf("%s: %s", f.Label, f.Value))
		}
	case executor.ItemsResponse:
		for index, item := range r.Items {
			rows = append(rows, fmt.Sprintf("#%d. %s (%s)", index, item.Label, item.ID))
		}
	default:
		rows = append(rows, "unknown response.")
	}
	return strings.Join(rows, "\n")
}
