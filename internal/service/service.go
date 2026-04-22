package service

import (
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func FormatTextOrMorse(data string) string {
	morseSymvols := strings.ContainsAny(data, ".-")
	letterCount := 0
	symbolsCount := 0
	for _, r := range data {
		if unicode.IsLetter(r) {
			letterCount++
		}
		if !unicode.IsLetter(r) && !unicode.IsSpace(r) {
			symbolsCount++
		}
	}

	if letterCount == 0 && symbolsCount == 0 {
		return data
	}

	if morseSymvols && symbolsCount > letterCount {
		return morse.ToText(data)
	}

	if symbolsCount < letterCount {
		return morse.ToMorse(data)
	}
	return data
}
