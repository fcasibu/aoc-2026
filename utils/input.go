package utils

import (
	"log"
	"os"
	"strings"
)

func ReadLines(date, name, sep string) []string {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	path := strings.Join([]string{dir, date, name}, "/")
	file, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(file)), sep)
}
