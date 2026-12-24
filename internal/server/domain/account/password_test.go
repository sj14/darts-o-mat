package account

import (
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		password string
		want     error
	}{
		{strings.Repeat("é", 7), ErrInvalidPassword},
		{strings.Repeat("é", 8), nil},
		{strings.Repeat("é", 36), nil},
		{strings.Repeat("é", 36) + "a", ErrInvalidPassword},
	} {
		if got := ValidatePassword(tc.password); got != tc.want {
			t.Errorf("ValidatePassword(%q) = %v, want %v", tc.password, got, tc.want)
		}
	}
}
