package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectWithConvert(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	if isMorse(input) {
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil
}

func isMorse(str string) bool {
	if str == "" {
		return false
	}

	for _, word := range strings.Split(str, " / ") {
		for _, char := range strings.Split(word, " ") {

			if char == "" {
				continue
			}

			for _, r := range char {
				if r != '.' && r != '-' {
					return false
				}
			}
		}
	}
	return true
}
