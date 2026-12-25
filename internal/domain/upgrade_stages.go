package domain

// The stages shown during an upgrade, in the order they run.
const (
	StagePrepare = "Preflight checks"
	StageHealth  = "Health checks"

	StageBackup = "Create and verify backup"

	StagePull    = "Pull image"
	StageDrain   = "Drain node"
	StageInstall = "Install Talos"
	StageReboot  = "Reboot"

	StageKubeImages     = "Pull images"
	StageKubeAPIServer  = "API server"
	StageKubeController = "Controller manager"
	StageKubeScheduler  = "Scheduler"
	StageKubeProxy      = "kube-proxy"
	StageKubelet        = "Kubelet"
	StageKubeManifests  = "System manifests"
)

func TalosStages() []string {
	return []string{StagePrepare, StagePull, StageDrain, StageInstall, StageReboot, StageHealth}
}

func KubernetesStages() []string {
	return []string{StagePrepare, StageKubeImages, StageKubeAPIServer, StageKubeController, StageKubeScheduler,
		StageKubeProxy, StageKubelet, StageKubeManifests, StageHealth}
}
