package main

import "testing"

func TestIsOxford3000(t *testing.T) {
	tests := []struct {
		name string
		word string
		want bool
	}{
		{
			name: "existing word",
			word: "April",
			want: true,
		},
		{
			name: "lowercase",
			word: "april",
			want: true,
		},
		{
			name: "uppercase",
			word: "APRIL",
			want: true,
		},
		{
			name: "single letter",
			word: "I",
			want: true,
		},
		{
			name: "non-existing word",
			word: "foobar",
			want: false,
		},
		{
			name: "empty string",
			word: "",
			want: false,
		},
		{
			name: "difficult word must be false",
			word: "anomaly",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsOxford3000(tt.word)

			if got != tt.want {
				t.Errorf("IsOxford3000(%q) = %v, want %v",
					tt.word, got, tt.want)
			}
		})
	}
}

func TestIsOxford5000(t *testing.T) {
	tests := []struct {
		name string
		word string
		want bool
	}{
		{
			name: "existing word in oxford 3000 and oxford 5000",
			word: "April",
			want: true,
		},
		{
			name: "lowercase",
			word: "april",
			want: true,
		},
		{
			name: "uppercase",
			word: "APRIL",
			want: true,
		},
		{
			name: "single letter",
			word: "I",
			want: true,
		},
		{
			name: "non-existing word",
			word: "foobar",
			want: false,
		},
		{
			name: "empty string",
			word: "",
			want: false,
		},
		{
			name: "a difficult word must be false",
			word: "anomaly",
			want: false,
		},
		{
			name: "existing word in oxford 5000, but not in oxford 3000",
			word: "firework",
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsOxford5000(tt.word)

			if got != tt.want {
				t.Errorf("IsOxford5000(%q) = %v, want %v",
					tt.word, got, tt.want)
			}
		})
	}
}
