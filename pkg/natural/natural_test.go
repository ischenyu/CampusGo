package natural

import "testing"

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"高三(1)班", "高三(2)班", -1},
		{"高三(2)班", "高三(10)班", -1},
		{"高三(10)班", "高三(11)班", -1},
		{"高三(10)班", "高三(2)班", 1},
		{"高三(1)班", "高三(1)班", 0},
		{"高一(1)班", "高三(1)班", -1},
		{"高三(01)班", "高三(1)班", 0},
		{"高三(1)班A", "高三(1)班B", -1},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Fatalf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
