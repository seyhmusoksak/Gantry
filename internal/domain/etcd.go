package domain

import (
	"cmp"
	"fmt"
	"slices"
)

type EtcdMember struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname"`
	Leader   bool   `json:"leader"`
	Learner  bool   `json:"learner"`
	Healthy  bool   `json:"healthy"`
	DBSize   int64  `json:"dbSize"`
	// Node is the address of the member's node that answers, or empty if there is no answer.
	Node string `json:"node"`
	// DBUsed is the used part of the database file. The rest is reclaimed by defragmentation.
	DBUsed    int64  `json:"dbUsed"`
	RaftIndex uint64 `json:"raftIndex"`
	Version   string `json:"version"`
}

// AlarmNoSpace reports that the database quota is full. It is the only known alarm that can be fixed.
const AlarmNoSpace = "NOSPACE"

type EtcdAlarm struct {
	Member string `json:"member"`
	Kind   string `json:"kind"`
}

// Text is the meaning of the alarm for the user.
func (a EtcdAlarm) Text() string {
	switch a.Kind {
	case AlarmNoSpace:
		return a.Member + ": database space quota exceeded, writes are rejected"
	case "CORRUPT":
		return a.Member + ": data corruption detected"
	}
	return a.Member + ": " + a.Kind
}

type Etcd struct {
	Available bool         `json:"available"`
	Error     string       `json:"error,omitempty"`
	Members   []EtcdMember `json:"members"`
	Alarms    []EtcdAlarm  `json:"alarms"`
}

// Voters returns the total and the healthy number of voting members.
func (e Etcd) Voters() (total, healthy int) {
	for _, m := range e.Members {
		if m.Learner {
			continue
		}
		total++
		if m.Healthy {
			healthy++
		}
	}
	return total, healthy
}

func quorum(voters int) int { return voters/2 + 1 }

// HasQuorum reports whether etcd can accept writes.
func (e Etcd) HasQuorum() bool {
	total, healthy := e.Voters()
	return e.Available && total > 0 && healthy >= quorum(total)
}

func (e Etcd) member(id string) (EtcdMember, error) {
	i := slices.IndexFunc(e.Members, func(m EtcdMember) bool { return m.ID == id })
	if !e.Available || i < 0 {
		return EtcdMember{}, NewError(CodeNotFound, "The etcd member was not found", nil)
	}
	return e.Members[i], nil
}

// CheckTransfer checks whether the member can hand over leadership safely.
func (e Etcd) CheckTransfer(id string) (EtcdMember, error) {
	m, err := e.member(id)
	if err != nil {
		return m, err
	}
	if !m.Leader || m.Node == "" {
		return m, NewError(CodeConflict, m.Hostname+" is no longer the leader", nil)
	}
	if _, healthy := e.Voters(); healthy < 2 {
		return m, NewError(CodeInvalid, "No other healthy member is available to take over leadership", nil)
	}
	return m, nil
}

// CheckRemoval allows only a member that does not answer to be removed, and only if quorum is kept. Removing
// a running member from the list would leave its node without etcd.
func (e Etcd) CheckRemoval(id string) (EtcdMember, error) {
	m, err := e.member(id)
	if err != nil {
		return m, err
	}
	if m.Healthy {
		return m, NewError(CodeInvalid, m.Hostname+" is responding. Only permanently lost members can be removed", nil)
	}
	if !e.HasQuorum() {
		return m, NewError(CodeInvalid, "etcd has no quorum, so membership cannot be changed. Restore the cluster from a backup", nil)
	}
	return m, nil
}

// MaintenanceOrder returns the members to defragment; the leader comes last so that it changes only once
// during the job.
func (e Etcd) MaintenanceOrder(ids []string) ([]EtcdMember, error) {
	total, healthy := e.Voters()
	if !e.Available || healthy < total {
		return nil, NewError(CodeInvalid, fmt.Sprintf("All members must be healthy: %[2]d of %[1]d are responding", total, healthy), nil)
	}
	var out []EtcdMember
	for _, id := range ids {
		m, err := e.member(id)
		if err != nil {
			return nil, err
		}
		if m.Node == "" {
			return nil, NewError(CodeUnreachable, m.Hostname+" is not responding", nil)
		}
		out = append(out, m)
	}
	if len(out) == 0 {
		return nil, NewError(CodeInvalid, "Select a member", nil)
	}
	slices.SortStableFunc(out, func(a, b EtcdMember) int { return cmp.Compare(rank(a.Leader), rank(b.Leader)) })
	return out, nil
}

func rank(last bool) int {
	if last {
		return 1
	}
	return 0
}

// CheckRejoin checks whether the etcd data of the node can be erased safely: the cluster must be working
// without it and the node must not be in the member list.
func (o Overview) CheckRejoin(address string) (Node, error) {
	i := slices.IndexFunc(o.Nodes, func(n Node) bool { return n.Address == address && n.Role == RoleControlPlane })
	if i < 0 {
		return Node{}, NewError(CodeNotFound, "The control plane node was not found", nil)
	}
	n := o.Nodes[i]
	switch {
	case !n.Reachable || n.Hostname == "":
		return n, NewError(CodeUnreachable, "The node is not responding", nil)
	case !o.Etcd.HasQuorum():
		return n, NewError(CodeInvalid, "Node data cannot be wiped while etcd has no quorum", nil)
	case slices.ContainsFunc(o.Etcd.Members, func(m EtcdMember) bool { return m.Hostname == n.Hostname }):
		return n, NewError(CodeInvalid, n.Hostname+" is still an etcd member. Remove it from the cluster first", nil)
	}
	return n, nil
}
