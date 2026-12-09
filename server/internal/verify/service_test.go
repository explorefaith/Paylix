package verify

import "testing"

func TestValidate(t *testing.T) {
	valid := Request{Provider: "bkash", TrxID: "FAKE12345A", Amount: 125000, OrderID: "order-8"}
	if err := Validate(valid); err != nil {
		t.Fatal(err)
	}
	cases := []Request{
		{Provider: "other", TrxID: "FAKE12345A", Amount: 100, OrderID: "order-8"},
		{Provider: "bkash", TrxID: "bad id", Amount: 100, OrderID: "order-8"},
		{Provider: "bkash", TrxID: "FAKE12345A", Amount: 0, OrderID: "order-8"},
		{Provider: "bkash", TrxID: "FAKE12345A", Amount: 100, OrderID: ""},
	}
	for _, tc := range cases {
		if err := Validate(tc); err == nil {
			t.Fatalf("invalid request accepted: %+v", tc)
		}
	}
}
