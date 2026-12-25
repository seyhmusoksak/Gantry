// Gantry: a desktop application for managing Talos Linux clusters.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	goruntime "runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"gantry/internal/adapters/inbound/wailsapi"
	"gantry/internal/adapters/outbound/kube"
	"gantry/internal/adapters/outbound/launcher"
	"gantry/internal/adapters/outbound/packets"
	"gantry/internal/adapters/outbound/power"
	"gantry/internal/adapters/outbound/releases"
	"gantry/internal/adapters/outbound/secrets"
	"gantry/internal/adapters/outbound/store"
	"gantry/internal/adapters/outbound/talos"
	"gantry/internal/app"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

// dataDirEnv is used in development and tests to keep away from real data.
const dataDirEnv = "GANTRY_DATA_DIR"

const appID = "app.gantry.Gantry"

type environment struct{ dataDir, kubeDir string }

func loadEnvironment() (environment, error) {
	if dir := os.Getenv(dataDirEnv); dir != "" {
		return environment{dir, filepath.Join(dir, "kube")}, nil
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return environment{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return environment{}, err
	}
	name := "Gantry"
	if goruntime.GOOS == "linux" { // Directories under ~/.config are lower case.
		name = "gantry"
	}
	return environment{filepath.Join(config, name), filepath.Join(home, ".kube")}, nil
}

// wire connects the adapters to the core. This is the only place where the dependencies meet.
func wire(env environment) ([]application.Service, *app.Jobs) {
	repo := store.NewClusters(env.dataDir)
	credentials := secrets.File{Dir: filepath.Join(env.dataDir, "secrets")}
	talosClient := talos.New()
	kubeClient := kube.New()
	kubeconfigs := kube.Files{Dir: env.kubeDir}
	tools := launcher.Launcher{ScriptDir: filepath.Join(env.dataDir, "launch")}

	jobs := app.NewJobs(wailsapi.EventSink{}, power.Awake{})
	targets := app.NewTargets(repo, credentials, talos.ConfigFile{}, talosClient)
	clusters := app.NewClusters(repo, credentials, talos.ConfigFile{}, kubeconfigs, targets, jobs, talosClient, kubeClient)
	overviews := app.NewOverviews(targets, talosClient, kubeClient)
	nodes := app.NewNodes(targets, overviews, talosClient, talosClient, kubeClient, jobs)
	runtime := app.NewRuntime(targets, talosClient, kubeClient, jobs)
	inspector := app.NewInspector(targets, talosClient)
	backups := app.NewBackups(targets, overviews, talosClient, store.Backups{Dir: filepath.Join(env.dataDir, "backups")}, tools)
	configs := app.NewConfigs(targets, talosClient, backups, jobs)
	proxies := app.NewProxies(configs, targets, talosClient, talos.ProxyConfig{})
	captures := app.NewCaptures(targets, talosClient, &packets.Analyzer{}, talosClient, kubeClient, wailsapi.EventSink{})
	upgrades := app.NewUpgrades(targets, overviews, backups, jobs, app.UpgradeDeps{
		Talos: talosClient, Kubernetes: talosClient, Scheduler: kubeClient,
		Releases: releases.New(), Compatibility: talos.Compatibility{},
	})
	restores := app.NewRestores(targets, overviews, backups, talosClient, jobs)
	etcd := app.NewEtcd(targets, overviews, talosClient, talosClient, jobs)
	logs := app.NewLogs(targets, talosClient, wailsapi.EventSink{})
	resources := app.NewResources(targets, talosClient)
	nodeEvents := app.NewEvents(targets, talosClient, wailsapi.EventSink{})
	terminals := app.NewTerminals(targets, talosClient, kubeClient, tools, wailsapi.EventSink{})
	access := app.NewAccess(targets, kubeconfigs, tools)

	return []application.Service{
		expose(wailsapi.NewClusterService(clusters)),
		expose(wailsapi.NewNodeService(overviews, nodes)),
		expose(wailsapi.NewRuntimeService(runtime)),
		expose(wailsapi.NewInspectService(inspector)),
		expose(wailsapi.NewCaptureService(captures)),
		expose(wailsapi.NewUpgradeService(upgrades, jobs)),
		expose(wailsapi.NewBackupService(backups, restores)),
		expose(wailsapi.NewEtcdService(etcd)),
		expose(wailsapi.NewConfigService(configs, proxies)),
		expose(wailsapi.NewLogService(logs)),
		expose(wailsapi.NewResourceService(resources, nodeEvents)),
		expose(wailsapi.NewTerminalService(terminals)),
		expose(wailsapi.NewAccessService(access)),
	}, jobs
}

// expose publishes a service to the interface with error codes; Wails does not apply the application-wide
// MarshalError to services.
func expose[T any](service *T) application.Service {
	return application.NewServiceWithOptions(service, application.ServiceOptions{MarshalError: wailsapi.MarshalError})
}

func main() {
	if ran, err := launcher.RunDashboard(); ran {
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	env, err := loadEnvironment()
	if err != nil {
		log.Fatal(err)
	}
	services, jobs := wire(env)
	mayQuit := wailsapi.QuitGuard(jobs)
	desktop := application.New(application.Options{
		Name:        "Gantry",
		Description: "Talos Linux cluster management",
		Services:    services,
		ShouldQuit:  mayQuit,
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux:       application.LinuxOptions{ApplicationID: appID},
	})
	window := desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Gantry", Width: 1280, Height: 820, MinWidth: 940, MinHeight: 600,
		BackgroundColour: application.NewRGB(10, 21, 24),
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 52,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		Linux: application.LinuxWindow{Icon: icon},
		URL:   "/",
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !mayQuit() {
			e.Cancel()
		}
	})
	if err := desktop.Run(); err != nil {
		log.Fatal(err)
	}
}
