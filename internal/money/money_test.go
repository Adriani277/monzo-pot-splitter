package money

import "testing"

func TestFormatGBP(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		amount Money
		want   string
	}{
		{name: "zero", amount: 0, want: "£0.00"},
		{name: "pence only", amount: 5, want: "£0.05"},
		{name: "pounds and pence", amount: 123456, want: "£1,234.56"},
		{name: "thousands", amount: 100000, want: "£1,000.00"},
		{name: "millions", amount: 123456789, want: "£1,234,567.89"},
		{name: "negative spend", amount: -510, want: "-£5.10"},
		{name: "negative thousands", amount: -123456, want: "-£1,234.56"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.amount.FormatGBP(); got != tt.want {
				t.Fatalf("FormatGBP(%d) = %q, want %q", tt.amount, got, tt.want)
			}
		})
	}
}
