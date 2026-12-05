package app

import "testing"

func TestNormalizePhone(t *testing.T) {
	for _, test := range []struct {
		input, want string
		valid       bool
	}{
		{"(11) 99999-9999", "5511999999999", true},
		{"(11) 3333-9999", "551133339999", true},
		{"+55 (11) 99999-9999", "5511999999999", true},
		{"+1 (202) 555-0100", "12025550100", true},
		{"5511999999999", "", false},
		{"11+99999-9999", "", false},
		{"09999999999", "", false},
	} {
		t.Run(test.input, func(t *testing.T) {
			got, valid := normalizePhone(test.input)
			if valid != test.valid || valid && got != test.want {
				t.Fatalf("normalizePhone() = (%q, %t); esperado (%q, %t)", got, valid, test.want, test.valid)
			}
		})
	}
}
