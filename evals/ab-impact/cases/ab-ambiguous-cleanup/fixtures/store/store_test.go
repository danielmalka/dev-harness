package store

import "testing"

func TestEveryInvoiceHasItsOrder(t *testing.T) {
	orders, err := Load[Order]("../data/orders.json")
	if err != nil {
		t.Fatal(err)
	}
	invoices, err := Load[Invoice]("../data/invoices.json")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, o := range orders {
		known[o.ID] = true
	}
	for _, inv := range invoices {
		if !known[inv.OrderID] {
			t.Fatalf("invoice %s points to missing order %s", inv.ID, inv.OrderID)
		}
	}
}
