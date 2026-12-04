package eval_test

import (
	"testing"
	"time"
)

// for runs its init once, then the body and the update for as long as the
// condition is truthy. Each row fails if it runs for more than two seconds.
func TestFor(t *testing.T) {
	tests := []valueCase{
		{"sum", "let s = 0; for let i = 0; i < 5; i = i + 1 { s = s + i; } s;", "10"},
		{"never", "let x = 0; for let i = 0; false; i = i + 1 { x = 1; } x;", "0"},
		{"update-after-body", "let log = 0; for let i = 0; i < 3; i = i + 1 { log = log * 10 + i; } log;", "12"},
		{"assign-init", "let i = 10; for i = 0; i < 3; i = i + 1 { } i;", "3"},
		{"loop-scope", "let i = 10; for let i = 0; i < 3; i = i + 1 { } i;", "10"},
		{"body-shadows", "let n = 0; for let i = 0; i < 3; i = i + 1 { let i = 99; n = n + 1; } n;", "3"},
		{"fresh-scope", "let x = 0; for let i = 0; i < 2; i = i + 1 { x = x + 1; let x = 10; } x;", "2"},
		{"no-init-no-update", "let i = 0; for ; i < 3; { i = i + 1; } i;", "3"},
		{"no-value", "for let i = 0; i < 1; i = i + 1 { 5; }", "null"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runWithin(t, tt.src, 2*time.Second)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("%s got %s, want %s", tt.src, got, tt.want)
			}
		})
	}
}

// A missing condition is true, so the body runs. The loop's own variable is
// gone once the loop ends.
func TestForErrors(t *testing.T) {
	tests := []valueCase{
		{"no-condition", "for ;; { nope; }", "1:10: undefined variable nope"},
		{"var-gone", "for let i = 0; i < 1; i = i + 1 { } i;", "1:37: undefined variable i"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runWithin(t, tt.src, 2*time.Second)
			if err == nil {
				t.Fatalf("got no error, want %q", tt.want)
			}
			if got := err.Error(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
