package report

import "testing"

var sample = []Row{{"Aluguel", 123456}, {"Estorno <vip>", -2500}}

func TestText(t *testing.T) {
	want := "Aluguel  R$ 1.234,56\nEstorno <vip>  R$ -25,00\n"
	if got := Text(sample); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSummary(t *testing.T) {
	want := "2 lançamentos, saldo R$ 1.209,56\n"
	if got := Summary(sample); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
