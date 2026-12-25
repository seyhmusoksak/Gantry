package domain

import (
	"fmt"
	"slices"
	"strings"
)

type UpgradeKind string

const (
	UpgradeTalos      UpgradeKind = "talos"
	UpgradeKubernetes UpgradeKind = "kubernetes"
)

// MinUpgradableTalos is the first Talos version in which a node reports its own installer image.
const MinUpgradableTalos = "v1.14.0"

type CheckLevel string

const (
	CheckOK      CheckLevel = "ok"
	CheckWarning CheckLevel = "warning"
	// CheckConfirm is a consequence the user has to accept explicitly.
	CheckConfirm CheckLevel = "confirm"
	CheckBlocker CheckLevel = "blocker"
)

type Check struct {
	Level  CheckLevel `json:"level"`
	Title  string     `json:"title"`
	Detail string     `json:"detail"`
}

type UpgradeNode struct {
	Address  string `json:"address"`
	Hostname string `json:"hostname"`
	KubeName string `json:"-"`
	Role     Role   `json:"role"`
	From     string `json:"from"`
	Image    string `json:"image"`
	// Cordoned indicates that the node was already unschedulable before the operation.
	Cordoned bool `json:"-"`
}

// UpgradePlan is the plan shown to the user before an upgrade and built again when starting.
type UpgradePlan struct {
	Kind   UpgradeKind   `json:"kind"`
	From   string        `json:"from"`
	Target string        `json:"target"`
	Nodes  []UpgradeNode `json:"nodes"`
	Checks []Check       `json:"checks"`
}

// First returns the first check of the given level.
func (p UpgradePlan) First(level CheckLevel) (Check, bool) {
	return first(p.Checks, level)
}

func first(checks []Check, level CheckLevel) (Check, bool) {
	for _, c := range checks {
		if c.Level == level {
			return c, true
		}
	}
	return Check{}, false
}

// NodesToUpgrade returns the nodes that have not reached the target yet, in the order they are handled.
// Workers come first; if the new version causes a problem, it shows before a control plane is touched.
func NodesToUpgrade(nodes []Node, target string) []UpgradeNode {
	out := []UpgradeNode{}
	for _, role := range []Role{RoleWorker, RoleUnknown, RoleControlPlane} {
		for _, n := range nodes {
			if n.Role == role && !AtLeast(n.TalosVersion, target) {
				out = append(out, UpgradeNode{Address: n.Address, Hostname: n.Hostname, KubeName: n.KubeName,
					Role: n.Role, From: n.TalosVersion, Cordoned: n.Unschedulable})
			}
		}
	}
	return out
}

// DisruptionChecks reports what the cluster loses while the nodes go down one by one.
func DisruptionChecks(o Overview, nodes []UpgradeNode) []Check {
	var checks []Check
	if slices.ContainsFunc(nodes, func(n UpgradeNode) bool { return n.Role == RoleControlPlane }) {
		switch total, healthy := o.Etcd.Voters(); {
		case total == 1:
			checks = append(checks, Check{CheckConfirm, "The Kubernetes API will be unavailable for several minutes",
				"The cluster has a single control plane node. Running pods are not affected while it reboots, but kubectl and pod scheduling are unavailable"})
		case healthy-1 < quorum(total):
			checks = append(checks, Check{CheckConfirm, "The Kubernetes API will be unavailable while control plane nodes reboot",
				fmt.Sprintf("etcd has %d members and loses quorum when one of them is down. Three members are required to upgrade without interruption", total)})
		}
	}
	open := 0 // number of workers that can accept pods
	var cordoned []string
	for _, n := range o.Nodes {
		if n.Unschedulable {
			cordoned = append(cordoned, n.Hostname)
		} else if n.Role == RoleWorker {
			open++
		}
	}
	if len(cordoned) > 0 {
		checks = append(checks, Check{CheckWarning, "Cordoned nodes: " + strings.Join(cordoned, ", "),
			"These nodes do not accept pods and remain cordoned after the upgrade. If an interrupted upgrade cordoned them, uncordon them before you continue"})
	}
	if open < 2 {
		checks = append(checks, Check{CheckConfirm, "Workloads will be interrupted", "Fewer than two worker nodes accept pods, so drained pods may have no node to move to"})
	}
	return checks
}

// ReadinessChecks checks whether the cluster is healthy enough to start an upgrade.
func ReadinessChecks(o Overview) []Check {
	var checks []Check
	add := func(ok bool, good string, bad Check) {
		if ok {
			bad = Check{Level: CheckOK, Title: good}
		}
		checks = append(checks, bad)
	}

	notReady := ""
	for _, n := range o.Nodes {
		if !n.Reachable || !n.Ready || n.Stage != "running" {
			notReady = n.Hostname
			if notReady == "" {
				notReady = n.Address
			}
			break
		}
	}
	add(len(o.Nodes) > 0 && notReady == "", fmt.Sprintf("All nodes are ready (%d)", len(o.Nodes)),
		Check{CheckBlocker, "Some nodes are not ready", notReady + " must be ready before the upgrade can start"})

	total, healthy := o.Etcd.Voters()
	add(o.Etcd.Available && total > 0 && healthy == total && len(o.Etcd.Alarms) == 0, "etcd is healthy",
		Check{CheckBlocker, "etcd is not healthy", fmt.Sprintf("%[2]d of %[1]d members are healthy, active alarms: %[3]d", total, healthy, len(o.Etcd.Alarms))})

	kubeNotReady := ""
	for _, n := range o.Nodes {
		if n.KubeReady == nil || !*n.KubeReady {
			kubeNotReady = n.Hostname
			break
		}
	}
	switch {
	case !o.Kubernetes.Available:
		add(false, "", Check{CheckBlocker, "The Kubernetes API is unreachable", o.Kubernetes.Error})
	default:
		add(kubeNotReady == "", "Kubernetes nodes are ready",
			Check{CheckBlocker, "Some nodes are not ready in Kubernetes", kubeNotReady + " is NotReady or not registered in Kubernetes"})
	}

	if n := len(o.Kubernetes.ProblemPods); n > 0 {
		p := o.Kubernetes.ProblemPods[0]
		checks = append(checks, Check{CheckWarning, fmt.Sprintf("Failing pods: %d", n),
			"For example " + p.Namespace + "/" + p.Name + " (" + p.Reason + "). The upgrade does not resolve this"})
	}
	return checks
}
