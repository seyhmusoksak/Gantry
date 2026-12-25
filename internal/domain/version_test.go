package domain

import "testing"

func TestNewUpgradePath(t *testing.T) {
	list := []string{"v1.13.9", "v1.14.8", "v1.14.10", "v1.14.9", "v1.15.0", "v1.15.1", "v1.16.0-alpha.0", "v1.16.0", "broken"}
	for _, tc := range []struct{ current, next, later string }{
		{"v1.14.8", "v1.14.10", "v1.15.1"},
		{"v1.14.10", "v1.15.1", ""},
		{"v1.16.0-alpha.0", "v1.16.0", ""},
		{"v1.16.0", "", ""},
		{"v1.12.0", "v1.13.9", ""},
		{"v1.11.0", "", ""},
	} {
		if got := NewUpgradePath(tc.current, list); got.Next != tc.next || got.Later != tc.later || got.Error != "" {
			t.Errorf("%s: %+v", tc.current, got)
		}
	}
	if NewUpgradePath("?", list).Error == "" {
		t.Error("an unparsable version was treated as up to date")
	}
}

func TestNodesToUpgrade(t *testing.T) {
	got := NodesToUpgrade([]Node{
		{Address: "cp", Role: RoleControlPlane, TalosVersion: "v1.14.8"},
		{Address: "w1", Role: RoleWorker, TalosVersion: "v1.14.9"}, // done in an interrupted job
		{Address: "w2", Role: RoleWorker, TalosVersion: "v1.14.8", Unschedulable: true},
	}, "v1.14.9")
	if len(got) != 2 || got[0].Address != "w2" || !got[0].Cordoned || got[1].Address != "cp" {
		t.Fatalf("%+v", got)
	}
}
