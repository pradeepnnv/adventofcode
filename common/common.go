package common

import (
	"bufio"
	"os"
)

func ReadInput(fName string) ([]string, error) {
	f, err := os.Open(fName)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	s := bufio.NewScanner(f)

	if s.Err() != nil {
		return nil, err
	}
	var input []string
	for s.Scan() {
		input = append(input, s.Text())
	}
	return input, nil
}
