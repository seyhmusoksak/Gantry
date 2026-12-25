package domain

import (
	"fmt"
	"time"
)

type Health string

const (
	HealthHealthy     Health = "healthy"
	HealthWarning     Health = "warning"
	HealthCritical    Health = "critical"
	HealthUnreachable Health = "unreachable"
)

type Problem struct {
	Severity Health `json:"severity"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Node     string `json:"node,omitempty"`
}

type ProblemPod struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Node      string `json:"node"`
	Reason    string `json:"reason"`
	Restarts  int32  `json:"restarts"`
}

type KubeNode struct {
	Name           string
	Addresses      []string
	KubeletVersion string
	Ready          bool
	Unschedulable  bool
}

type Kubernetes struct {
	Available   bool         `json:"available"`
	Error       string       `json:"error,omitempty"`
	Version     string       `json:"version"`
	PodCount    int          `json:"podCount"`
	ProblemPods []ProblemPod `json:"problemPods"`
	Nodes       []KubeNode   `json:"-"`
}

type Overview struct {
	ClusterID  string     `json:"clusterId"`
	Health     Health     `json:"health"`
	Problems   []Problem  `json:"problems"`
	Nodes      []Node     `json:"nodes"`
	Etcd       Etcd       `json:"etcd"`
	Kubernetes Kubernetes `json:"kubernetes"`
	CheckedAt  time.Time  `json:"checkedAt"`
}

// Evaluate derives the health of the cluster and the list of problems from the collected data.
func Evaluate(nodes []Node, etcd Etcd, kube Kubernetes) (Health, []Problem) {
	problems := []Problem{}
	add := func(s Health, title, detail, node string) {
		problems = append(problems, Problem{Severity: s, Title: title, Detail: detail, Node: node})
	}

	reachable := 0
	for _, n := range nodes {
		name := n.Hostname
		if name == "" {
			name = n.Address
		}
		if !n.Reachable {
			sev := HealthWarning
			if n.Role == RoleControlPlane {
				sev = HealthCritical
			}
			add(sev, name+" is unreachable", n.Error, n.Address)
			continue
		}
		reachable++
		if !n.Ready {
			detail := "Stage: " + n.Stage
			if len(n.Unmet) > 0 {
				detail = n.Unmet[0]
			}
			add(HealthWarning, name+" is not ready", detail, n.Address)
		}
		if n.KubeReady != nil && !*n.KubeReady {
			add(HealthWarning, name+" is not ready in Kubernetes", "The kubelet reports NotReady", n.Address)
		}
		if n.Unschedulable {
			add(HealthWarning, name+" is cordoned", "Scheduling is disabled, possibly by an interrupted upgrade. Uncordon the node from its Actions menu", n.Address)
		}
	}
	if len(nodes) == 0 || reachable == 0 {
		if len(problems) == 0 {
			add(HealthCritical, "The cluster is unreachable", "No node responded", "")
		}
		return HealthUnreachable, problems
	}

	if !etcd.Available {
		add(HealthCritical, "etcd status is unavailable", etcd.Error, "")
	} else {
		total, healthy := etcd.Voters()
		switch {
		case total > 0 && healthy < quorum(total):
			add(HealthCritical, "etcd has lost quorum", fmt.Sprintf("%[2]d of %[1]d members are healthy", total, healthy), "")
		case healthy < total:
			add(HealthWarning, "etcd is degraded", fmt.Sprintf("%[2]d of %[1]d members are healthy", total, healthy), "")
		}
		for _, a := range etcd.Alarms {
			add(HealthCritical, "etcd alarm", a.Text(), "")
		}
	}

	if !kube.Available {
		add(HealthWarning, "The Kubernetes API is unreachable", kube.Error, "")
	} else if n := len(kube.ProblemPods); n > 0 {
		add(HealthWarning, fmt.Sprintf("Failing pods: %d", n), "See the failing pods list for details", "")
	}

	health := HealthHealthy
	for _, p := range problems {
		if p.Severity == HealthCritical {
			return HealthCritical, problems
		}
		health = HealthWarning
	}
	return health, problems
}

// DisruptionRisk reports whether etcd quorum would be lost if the node were stopped. It returns an empty
// string if there is no risk. Uncertainty counts as a risk.
func DisruptionRisk(node Node, etcd Etcd) string {
	if node.Role == RoleWorker {
		return ""
	}
	if !etcd.Available {
		return "etcd status is unknown. Stopping this node may make the cluster unavailable"
	}
	total, healthy := etcd.Voters()
	if total == 1 {
		return "This is the only control plane node. The Kubernetes API will be unavailable until it returns"
	}
	for _, m := range etcd.Members {
		if m.Hostname == node.Hostname && (!m.Healthy || m.Learner) {
			return "" // It does not contribute to quorum anyway.
		}
	}
	if healthy-1 < quorum(total) {
		return fmt.Sprintf("etcd will lose quorum: only %[2]d of %[1]d members will remain healthy", total, healthy-1)
	}
	return ""
}
