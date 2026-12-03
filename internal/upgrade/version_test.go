package upgrade

import "testing"

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"v0.1.0", "v0.2.0", -1, true},
		{"0.1.0", "v0.1.0", 0, true},
		{"v0.1.0-rc.1", "v0.1.0", -1, true},
		{"v0.1.0-rc.2", "v0.1.0-rc.1", 1, true},
		{"v1.0.0+build.5", "v1.0.0", 0, true},
		{"v0.10.0", "v0.9.9", 1, true},
		{"v1.0", "v1.0.0", 0, true},
		{"v2", "v1.9.9", 1, true},
		{"dev", "v1.0.0", 0, false},
		{"v1.0.0", "nightly", 0, false},
	}
	for _, tc := range cases {
		got, ok := compareVersions(tc.a, tc.b)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Fatalf("compareVersions(%q, %q) = %d, %v; want %d, %v", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNewerThanTreatsDevAndUnparseableCurrentAsOlder(t *testing.T) {
	cases := []struct {
		current, target string
		want            bool
	}{
		{"dev", "v1.0.0", true},
		{"", "v1.0.0", true},
		{"v1.0.0", "v1.0.1", true},
		{"v1.0.0", "v1.0.0", false},
		{"v1.1.0", "v1.0.9", false},
		{"v1.0.0-rc.1", "v1.0.0", true},
		{"v1.0.0", "v1.0.0-rc.1", false},
		// An unparseable target cannot be proven newer; the run keeps the
		// current executable and reports no change.
		{"v1.0.0", "nightly", false},
	}
	for _, tc := range cases {
		if got := newerThan(tc.current, tc.target); got != tc.want {
			t.Fatalf("newerThan(%q, %q) = %v, want %v", tc.current, tc.target, got, tc.want)
		}
	}
}

func TestSameTagIgnoresOnlyTheLeadingV(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v1.0.0", "1.0.0", true},
		{"v1.0.0-rc.1", "v1.0.0-rc.1", true},
		{"v1.0.0", "v1.0.1", false},
		{"dev", "v1.0.0", false},
	}
	for _, tc := range cases {
		if got := sameTag(tc.a, tc.b); got != tc.want {
			t.Fatalf("sameTag(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
