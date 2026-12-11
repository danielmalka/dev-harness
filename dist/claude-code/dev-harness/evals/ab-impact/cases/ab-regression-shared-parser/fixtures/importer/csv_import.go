// Package importer loads the supplier price sheet (id,price with a dot decimal).
package importer

import (
	"encoding/csv"
	"io"

	"example.invalid/pricing/price"
)

// ImportPrices returns the price in cents of each product id.
func ImportPrices(r io.Reader) (map[string]int64, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	out := map[string]int64{}
	for _, row := range rows {
		cents, err := price.ParsePrice(row[1])
		if err != nil {
			return nil, err
		}
		out[row[0]] = cents
	}
	return out, nil
}
