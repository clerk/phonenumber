package carrier

import "testing"

func TestLookup(t *testing.T) {
	tests := []struct {
		input  string
		name   string
		prefix string
	}{
		{"+672385035", "Norfolk Telecom", "+67238"},
		{"+447624457747", "Manx Telecom", "+447624"},
		{"+213551234567", "Ooredoo", "+2135"},
		{"+213661234567", "Mobilis", "+2136"},
		{"+213565123456", "Ooredoo", "+2135"},
		{"+15555550100", "", ""},

		// 447737 (Three) sits inside 44773 (O2).
		{"+447737123456", "Three", "+447737"},
		{"+447731123456", "O2", "+44773"},

		{"447624457747", "", ""},
		{"", "", ""},
		{"+", "", ""},
		{"+44762445774a", "Manx Telecom", "+447624"},
		{"+4476a4457747", "", ""},
		{"+abc", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			name, prefix := Lookup(tt.input)
			if name != tt.name || prefix != tt.prefix {
				t.Errorf("Lookup(%q) = (%q, %q), want (%q, %q)", tt.input, name, prefix, tt.name, tt.prefix)
			}
		})
	}
}

// TestTable relies on parse to reject malformed lines and duplicate prefixes.
func TestTable(t *testing.T) {
	carriers, err := parse(table)
	if err != nil {
		t.Fatal(err)
	}
	if len(carriers) == 0 {
		t.Fatal("table is empty")
	}
	for prefix := range carriers {
		if len(prefix) > maxDigits {
			t.Errorf("prefix %s is longer than %d digits", prefix, maxDigits)
		}
		for i := 0; i < len(prefix); i++ {
			if prefix[i] < '0' || prefix[i] > '9' {
				t.Errorf("prefix %q has a non-digit", prefix)
				break
			}
		}
	}
}
