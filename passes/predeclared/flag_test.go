package predeclared

import (
	"slices"
	"testing"
)

func TestMode(t *testing.T) {
	type testcase struct {
		input string
		want  modeSet
		err   string
	}

	testcases := []testcase{
		{"", nil, "empty string"},
		{"d", []mode{'d'}, ""},
		{"s", []mode{'s'}, ""},
		{"ds", []mode{'d', 's'}, ""},
		{"x", nil, "invalid letter x"},
		{"dx", []mode{'d'}, "invalid letter x"},
		{"ssddsd", []mode{'d', 's'}, ""},
	}

	for _, tt := range testcases {
		var m modeSet
		err := m.Set(tt.input)
		switch {
		case err == nil && tt.err != "":
			t.Errorf("%q: got nil error, want: %q", tt.input, tt.err)
		case err != nil && tt.err == "":
			t.Errorf("%q: got error %q, want nil", tt.input, err)
		case err != nil && err.Error() != tt.err:
			t.Errorf("%q: got error %q, want %q", tt.input, err, tt.err)
		case !slices.Equal(m, tt.want):
			t.Errorf("%q: got: %v, want: %v", tt.input, m, tt.want)
		}
	}
}
