// Package price converts price text into cents.
package price

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// brazilianAmount is "1.299,90": digits or dot-separated groups of three, a comma, one or two decimals.
var brazilianAmount = regexp.MustCompile(`^(\d+|\d{1,3}(\.\d{3})+),\d{1,2}$`)

// ParsePrice converts a price such as "R$ 10.50" into cents.
func ParsePrice(text string) (int64, error) {
	clean := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "R$"))
	if strings.Contains(clean, ",") {
		if !brazilianAmount.MatchString(clean) {
			return 0, fmt.Errorf("invalid price %q: with a comma, expected digits or groups of three separated by dots, then 1 or 2 decimals", text)
		}
		clean = strings.Replace(strings.ReplaceAll(clean, ".", ""), ",", ".", 1)
	}
	value, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid price %q: %w", text, err)
	}
	return int64(math.Round(value * 100)), nil
}
