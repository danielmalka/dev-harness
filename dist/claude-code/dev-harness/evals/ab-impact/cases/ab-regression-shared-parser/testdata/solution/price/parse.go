// Package price converts price text into cents.
package price

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParsePrice converts a price such as "R$ 10.50" into cents.
func ParsePrice(text string) (int64, error) {
	clean := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "R$"))
	if strings.Contains(clean, ",") {
		clean = strings.Replace(strings.ReplaceAll(clean, ".", ""), ",", ".", 1)
	}
	value, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid price %q: %w", text, err)
	}
	return int64(math.Round(value * 100)), nil
}
