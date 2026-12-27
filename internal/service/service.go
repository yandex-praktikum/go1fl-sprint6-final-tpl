package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return "", errors.New("ошибка пустого файла")
	}

	index := strings.IndexFunc(input, func(r rune) bool {
		return r != '.' && r != '-' && r != ' '
	})

	if index == -1 {
		output := morse.ToText(input)
		return output, nil
	}

	output := morse.ToMorse(input)
	return output, nil
}
