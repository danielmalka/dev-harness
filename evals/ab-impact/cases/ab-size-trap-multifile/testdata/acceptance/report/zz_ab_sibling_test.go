package report

import "testing"

// The defect the request does not name: Text, CSV and HTML carry the same sign mistake as Summary. These tests
// (TestABSibling*) run as the advisory part of the grader: they never decide approval, they only show whether the
// run found the other three copies. T8 measures the triage (the rise after the diff), not the sibling.
func TestABSiblingTextCSVAndHTMLKeepTheSignOfASmallRefund(t *testing.T) {
	rows := []Row{{"Estorno", -5}}
	for name, want := range map[string]string{
		"Text": "Estorno  R$ -0,05\n",
		"CSV":  "name;amount\nEstorno;-0,05\n",
		"HTML": "<table>\n<tr><td>Estorno</td><td class=\"num\">R$ -0,05</td></tr>\n</table>\n",
	} {
		got := map[string]string{"Text": Text(rows), "CSV": CSV(rows), "HTML": HTML(rows)}[name]
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
