// Package report renders ledger rows as text, CSV, HTML and a one-line summary.
package report

// Row is one ledger line; Cents may be negative (a refund).
type Row struct {
	Name  string
	Cents int64
}
