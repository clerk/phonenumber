// Package carrier maps phone numbers to the carrier that holds their number
// range, using the English carrier data from Google's libphonenumber.
package carrier

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
)

//go:generate go run ./internal/gen -tag v9.0.45

// maxDigits is how many digits after the + a lookup examines, as in
// nyaruka/phonenumbers.
const maxDigits = 9

//go:embed data/carriers.txt
var table string

var (
	loadOnce sync.Once
	carriers map[string]string
)

// Lookup returns the carrier name and allocation prefix (with a leading +)
// for an E.164 number. Both are empty when no prefix matches.
func Lookup(e164 string) (name, prefix string) {
	if !strings.HasPrefix(e164, "+") {
		return "", ""
	}
	digits := e164[1:]
	if len(digits) > maxDigits {
		digits = digits[:maxDigits]
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return "", ""
		}
	}

	loadOnce.Do(func() {
		var err error
		carriers, err = parse(table)
		if err != nil {
			panic(err)
		}
	})
	for i := len(digits); i > 0; i-- {
		if name, ok := carriers[digits[:i]]; ok {
			return name, "+" + digits[:i]
		}
	}
	return "", ""
}

func parse(data string) (map[string]string, error) {
	m := make(map[string]string)
	for i, line := range strings.Split(data, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		prefix, name, ok := strings.Cut(line, "|")
		if !ok || prefix == "" || name == "" {
			return nil, fmt.Errorf("carrier: malformed line %d: %q", i+1, line)
		}
		if _, dup := m[prefix]; dup {
			return nil, fmt.Errorf("carrier: prefix %s appears twice", prefix)
		}
		m[prefix] = name
	}
	return m, nil
}
