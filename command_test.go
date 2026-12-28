package main

import "testing"

func TestMoveCommand(t *testing.T) {
	tests := []struct {
		mode         mode
		amount, rate string
		want         string // empty means an error is expected
	}{
		{revolutions, "1", "60", "G1 R1 F60"},
		{revolutions, " -2.5 ", "0.1", "G1 R-2.5 F0.1"},
		{revolutions, "1", "300", "G1 R1 F300"},
		{revolutions, "1", "301", ""},
		{revolutions, "1", "0", ""},
		{revolutions, "", "60", ""},
		{revolutions, "NaN", "60", ""},
		{revolutions, "1", "Inf", ""},
		{revolutions, "1e9", "60", ""},
		{steps, "1600", "1600", "G1 S1600 F60"},
		{steps, "-1000000", "8000", "G1 S-1000000 F300"},
		{steps, "10", "100", "G1 S10 F3.75"},
		{steps, "1.5", "1600", ""},
		{steps, "10", "8001", ""},
		{steps, "10", "2", ""},
	}
	for _, tt := range tests {
		got, err := moveCommand(tt.mode, tt.amount, tt.rate)
		if got != tt.want || (err != nil) != (tt.want == "") {
			t.Errorf("moveCommand(%v, %q, %q) = %q, %v; want %q",
				tt.mode, tt.amount, tt.rate, got, err, tt.want)
		}
	}
}
