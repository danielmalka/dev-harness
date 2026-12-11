package orders

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(h http.Handler, method, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, "/orders", strings.NewReader(body)))
	return w
}

func TestCreateAndList(t *testing.T) {
	h := NewServer()
	if w := call(h, "POST", `{"item":"cup","quantity":2}`); w.Code != http.StatusCreated {
		t.Fatalf("create status = %d", w.Code)
	}
	var got []Order
	if err := json.Unmarshal(call(h, "GET", "").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Item != "cup" || got[0].Quantity != 2 {
		t.Fatalf("list = %+v", got)
	}
}

func TestCreateRejectsInvalid(t *testing.T) {
	if w := call(NewServer(), "POST", `{"item":"","quantity":0}`); w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", w.Code)
	}
}
