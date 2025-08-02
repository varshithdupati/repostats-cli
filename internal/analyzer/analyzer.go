package analyzer

import (
	"bufio"
	"io"
	"strings"
)

type Stats struct {
	TotalLines int
	Errors     int
	Warnings   int
}

func ParseLog(r io.Reader) (Stats, error) {
	s := Stats{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		s.TotalLines++
		low := strings.ToLower(line)
		if strings.Contains(low, "error") {
			s.Errors++
		}
		if strings.Contains(low, "warn") {
			s.Warnings++
		}
	}
	return s, scanner.Err()
}
