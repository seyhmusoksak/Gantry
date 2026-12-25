package domain

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// Version is a version in the form "v1.14.8".
type Version struct {
	Major, Minor, Patch int
	Pre                 string
}

func ParseVersion(s string) (Version, bool) {
	core, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(s), "v"), "+")
	core, pre, _ := strings.Cut(core, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, false
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return Version{}, false
		}
		n[i] = v
	}
	return Version{n[0], n[1], n[2], pre}, true
}

func (v Version) String() string {
	s := fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	return s
}

func (v Version) Compare(o Version) int {
	if c := cmp.Or(cmp.Compare(v.Major, o.Major), cmp.Compare(v.Minor, o.Minor), cmp.Compare(v.Patch, o.Patch)); c != 0 {
		return c
	}
	switch { // A pre-release is older than the stable version with the same number.
	case v.Pre == o.Pre:
		return 0
	case v.Pre == "":
		return 1
	case o.Pre == "":
		return -1
	}
	return cmp.Compare(v.Pre, o.Pre)
}

// UpgradePath shows the step that can be taken after the current version.
type UpgradePath struct {
	Current string `json:"current"`
	// Next is the version that can be installed now, or empty if up to date.
	Next string `json:"next"`
	// Later is the version that becomes available after Next.
	Later string `json:"later"`
	Error string `json:"error,omitempty"`
}

// NewUpgradePath does not skip minors and leads to the latest patch of the current minor first.
func NewUpgradePath(current string, available []string) UpgradePath {
	path := UpgradePath{Current: current}
	cur, ok := ParseVersion(current)
	if !ok {
		path.Error = "The installed version could not be parsed"
		return path
	}
	var patch, minor Version // newest version in the same minor and in the next one
	for _, s := range available {
		v, ok := ParseVersion(s)
		if !ok || v.Pre != "" || v.Major != cur.Major || v.Compare(cur) <= 0 {
			continue
		}
		if v.Minor == cur.Minor && v.Compare(patch) > 0 {
			patch = v
		}
		if v.Minor == cur.Minor+1 && v.Compare(minor) > 0 {
			minor = v
		}
	}
	for _, v := range []Version{patch, minor} {
		switch {
		case v == Version{}:
		case path.Next == "":
			path.Next = v.String()
		default:
			path.Later = v.String()
		}
	}
	return path
}

// LowestVersion returns the oldest valid version in the list.
func LowestVersion(versions []string) string {
	var low Version
	found := false
	for _, s := range versions {
		if v, ok := ParseVersion(s); ok && (!found || v.Compare(low) < 0) {
			low, found = v, true
		}
	}
	if !found {
		return ""
	}
	return low.String()
}

// AtLeast reports whether version is want or newer.
func AtLeast(version, want string) bool {
	v, ok1 := ParseVersion(version)
	w, ok2 := ParseVersion(want)
	return ok1 && ok2 && v.Compare(w) >= 0
}
