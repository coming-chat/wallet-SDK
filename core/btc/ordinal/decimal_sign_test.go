package ordinal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewDecimalFromString_NegativeFraction(t *testing.T) {
	// Regression: for a value in (-1, 0] the integer part is "-0", which big.Int
	// stores as 0 (sign lost). The old code decided the sign from the multiplied
	// value's Sign(), so it added the decimal part as positive — turning "-0.5"
	// into 0.5. The sign must come from the original string.
	cases := map[string]string{
		"-0.5":                  "-0.5",
		"-0.25":                 "-0.25",
		"-0.000000000000000001": "-0.000000000000000001",
		"-1.5":                  "-1.5",
		"-1":                    "-1",
		"0.5":                   "0.5",
		"1.25":                  "1.25",
		"0":                     "0",
	}
	for in, want := range cases {
		d, _, err := NewDecimalFromString(in)
		require.NoError(t, err, "input %q", in)
		require.Equal(t, want, d.String(), "input %q", in)
	}
}
