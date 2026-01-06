package csvparser

import (
	"bufio"
	"errors"
	"os"
	"strings"

	"my_generator_prime/pirate"
)

func Parse(path string) ([]*pirate.Pirate, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var pirates []*pirate.Pirate
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Split(line, ";")
		if len(parts) != 3 {
			return nil, errors.New("format CSV invalide")
		}

		name := strings.TrimSpace(parts[0])
		prime := strings.TrimSpace(parts[1])
		img := strings.Trim(parts[2], "\"")

		p, err := pirate.New(name, prime, img)
		if err != nil {
			return nil, err
		}

		pirates = append(pirates, p)
	}

	return pirates, nil
}
