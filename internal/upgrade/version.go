package upgrade

import (
	"strconv"
	"strings"
)

// version is the subset of a release tag the self-upgrade decision needs: the
// numeric components, a prerelease suffix and nothing else. A tag that does not
// fit this shape (for example the development default "dev") is not comparable.
type version struct {
	numbers []int
	// prerelease is empty for a release and set for a prerelease. An empty
	// value sorts above any suffix with the same numeric components.
	prerelease string
}

// parseVersion accepts an optional leading v, dot-separated numeric components,
// an optional prerelease after the first '-' and ignores build metadata after
// '+'. A component that is not a number makes the whole tag unparseable.
func parseVersion(raw string) (version, bool) {
	text := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if text == "" {
		return version{}, false
	}
	if i := strings.IndexByte(text, '+'); i >= 0 {
		text = text[:i]
	}
	pre := ""
	if i := strings.IndexByte(text, '-'); i >= 0 {
		pre = text[i+1:]
		text = text[:i]
		if pre == "" {
			return version{}, false
		}
	}
	parts := strings.Split(text, ".")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			return version{}, false
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return version{}, false
		}
		numbers = append(numbers, number)
	}
	return version{numbers: numbers, prerelease: pre}, true
}

// compareVersions compares two tags numerically. A missing numeric component is
// zero, so v1.0 equals v1.0.0. A prerelease is lower than its release; two
// prereleases compare lexically, which is enough to keep an obvious rc.2 above
// rc.1 without pretending to implement the whole SemVer ordering. ok is false
// when either side is not comparable.
func compareVersions(a, b string) (int, bool) {
	left, leftOK := parseVersion(a)
	right, rightOK := parseVersion(b)
	if !leftOK || !rightOK {
		return 0, false
	}
	count := len(left.numbers)
	if len(right.numbers) > count {
		count = len(right.numbers)
	}
	for i := 0; i < count; i++ {
		var l, r int
		if i < len(left.numbers) {
			l = left.numbers[i]
		}
		if i < len(right.numbers) {
			r = right.numbers[i]
		}
		switch {
		case l < r:
			return -1, true
		case l > r:
			return 1, true
		}
	}
	switch {
	case left.prerelease == "" && right.prerelease != "":
		return 1, true
	case left.prerelease != "" && right.prerelease == "":
		return -1, true
	case left.prerelease < right.prerelease:
		return -1, true
	case left.prerelease > right.prerelease:
		return 1, true
	}
	return 0, true
}

// newerThan reports whether target is newer than current. An unparseable
// current tag (the development default "dev") is always older, so a first
// install can upgrade it. An unparseable target is never proven newer, so the
// run reports no change rather than guessing.
func newerThan(current, target string) bool {
	order, ok := compareVersions(current, target)
	if ok {
		return order < 0
	}
	_, currentOK := parseVersion(current)
	_, targetOK := parseVersion(target)
	return !currentOK && targetOK
}

// sameTag reports whether two tags name the same release for the explicit
// --to comparison: the leading v is presentation, nothing else is normalized.
func sameTag(a, b string) bool {
	return strings.TrimPrefix(strings.TrimSpace(a), "v") == strings.TrimPrefix(strings.TrimSpace(b), "v")
}
