package main

import "testing"

func Test_oct(t *testing.T) {
	tests := []struct {
		name string
		dez  int
		oct  int
	}{
		{name: "0 -> 0", dez: 0, oct: 0},
		{name: "1 -> 1", dez: 1, oct: 1},
		{name: "7 -> 7", dez: 7, oct: 7},
		{name: "8 -> 10", dez: 8, oct: 10},
		{name: "9 -> 11", dez: 9, oct: 11},
		{name: "64 -> 100", dez: 64, oct: 100},
		{name: "83 -> 123", dez: 83, oct: 123},
		{name: "100 -> 144", dez: 100, oct: 144},
		{name: "511 -> 777", dez: 511, oct: 777},
		{name: "512 -> 1000", dez: 512, oct: 1000},
		{name: "7562 -> 16612", dez: 7562, oct: 16612},
		{name: "12345 -> 30071", dez: 12345, oct: 30071},
		{name: "100000 -> 303240", dez: 100000, oct: 303240},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := oct(tt.dez); got != tt.oct {
				t.Errorf("oct(%d) = %v, want %v", tt.dez, got, tt.oct)
			}
		})
	}
}
