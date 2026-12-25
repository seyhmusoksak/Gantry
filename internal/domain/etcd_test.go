package domain

import (
	"errors"
	"testing"
)

func etcdMembers(leader string, down ...string) Etcd {
	e := Etcd{Available: true}
	for _, id := range []string{"a", "b", "c"} {
		m := EtcdMember{ID: id, Hostname: id, Healthy: true, Leader: id == leader, Node: "ip-" + id}
		for _, d := range down {
			if d == id {
				m.Healthy, m.Node = false, ""
			}
		}
		e.Members = append(e.Members, m)
	}
	return e
}

func TestEtcdRules(t *testing.T) {
	if _, err := etcdMembers("a").CheckTransfer("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := etcdMembers("a").CheckTransfer("b"); CodeOf(err) != CodeConflict {
		t.Fatal("a member that is not the leader handed over", err)
	}
	if _, err := etcdMembers("a", "b", "c").CheckTransfer("a"); CodeOf(err) != CodeInvalid {
		t.Fatal("handed over with nobody to take over", err)
	}

	if _, err := etcdMembers("a", "c").CheckRemoval("c"); err != nil {
		t.Fatal(err)
	}
	if _, err := etcdMembers("a").CheckRemoval("c"); CodeOf(err) != CodeInvalid {
		t.Fatal("a running member was removed", err)
	}
	if _, err := etcdMembers("a", "b", "c").CheckRemoval("c"); CodeOf(err) != CodeInvalid {
		t.Fatal("removed without quorum", err)
	}
	if _, err := etcdMembers("a").CheckRemoval("x"); CodeOf(err) != CodeNotFound {
		t.Fatal(err)
	}

	order, err := etcdMembers("a").MaintenanceOrder([]string{"a", "b", "c"})
	if err != nil || order[0].ID != "b" || order[2].ID != "a" {
		t.Fatalf("the leader is not last: %+v %v", order, err)
	}
	if _, err := etcdMembers("a", "c").MaintenanceOrder([]string{"a"}); CodeOf(err) != CodeInvalid {
		t.Fatal("maintenance started with a member missing", err)
	}
}

func TestCheckRejoin(t *testing.T) {
	node := Node{Address: "ip-d", Hostname: "d", Role: RoleControlPlane, Reachable: true}
	if _, err := (Overview{Nodes: []Node{node}, Etcd: etcdMembers("a")}).CheckRejoin("ip-d"); err != nil {
		t.Fatal(err)
	}
	if _, err := (Overview{Nodes: []Node{node}, Etcd: etcdMembers("a", "b", "c")}).CheckRejoin("ip-d"); CodeOf(err) != CodeInvalid {
		t.Fatal("wiped without quorum", err)
	}
	if _, err := (Overview{Nodes: []Node{node}}).CheckRejoin("ip-d"); CodeOf(err) != CodeInvalid {
		t.Fatal("wiped while the etcd state was unknown", err)
	}
	node.Hostname = "c"
	if _, err := (Overview{Nodes: []Node{node}, Etcd: etcdMembers("a", "c")}).CheckRejoin("ip-d"); CodeOf(err) != CodeInvalid {
		t.Fatal("a node that is a member was wiped", err)
	}
}

func TestRestorePlan(t *testing.T) {
	cp := func(host string, up bool) Node {
		return Node{Address: "ip-" + host, Hostname: host, Role: RoleControlPlane, Reachable: up}
	}
	level := func(p RestorePlan, l CheckLevel) (n int) {
		for _, c := range p.Checks {
			if c.Level == l {
				n++
			}
		}
		return n
	}
	o := Overview{Nodes: []Node{cp("a", true), cp("b", true), {Address: "w", Role: RoleWorker, Reachable: true}}, Etcd: etcdMembers("a")}
	p := NewRestorePlan("lab", Backup{}, nil, o, nil)
	if level(p, CheckBlocker) != 0 || len(p.Targets()) != 2 || !p.SaveFirst || p.Phrase != "lab" {
		t.Fatalf("%+v", p)
	}
	if p := NewRestorePlan("lab", Backup{}, errors.New("broken"), o, nil); level(p, CheckBlocker) != 1 {
		t.Fatal("a damaged backup was accepted")
	}

	// etcd is down, one control plane is missing, and the disk of the other was wiped in the previous
	// attempt.
	o = Overview{Nodes: []Node{cp("a", true), cp("b", false)}}
	q := NewRestorePlan("lab", Backup{}, nil, o, map[string]bool{"ip-a": true})
	if level(q, CheckBlocker) != 0 || len(q.Targets()) != 1 || q.SaveFirst || !q.Nodes[0].Waiting {
		t.Fatalf("%+v", q)
	}
	if _, wipes := q.First(CheckConfirm); !wipes || level(q, CheckConfirm) != 4 {
		t.Fatalf("%+v", q.Checks)
	}

	o.Nodes = []Node{cp("a", false), {Address: "x", Role: RoleUnknown, Reachable: true}}
	if p := NewRestorePlan("lab", Backup{}, nil, o, nil); level(p, CheckBlocker) != 2 {
		t.Fatalf("%+v", p.Checks)
	}
}
