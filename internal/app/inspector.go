package app

import (
	"context"
	"path"
	"strconv"
	"time"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

const (
	fileViewLimit = 1 << 20
	maxLinkHops   = 8
)

var shellDirs = []string{"/bin", "/usr/bin", "/usr/local/bin", "/busybox"}

// Inspector shows the inside of a node, read-only: processes, network and files.
type Inspector struct {
	targets *Targets
	reader  ports.NodeInspector
	timeout time.Duration
	cpu     cpuSampler
}

func NewInspector(targets *Targets, reader ports.NodeInspector) *Inspector {
	return &Inspector{targets: targets, reader: reader, timeout: defaultProbeTimeout}
}

func (i *Inspector) Processes(ctx context.Context, clusterID, node string) ([]domain.Process, error) {
	target, err := i.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, i.timeout)
	defer cancel()
	list, err := i.reader.Processes(ctx, target, node)
	if err != nil {
		return nil, err
	}
	// A PID can be reused, so the key also contains the command.
	id := func(p domain.Process) string { return strconv.Itoa(int(p.PID)) + p.Command }
	seconds := map[string]float64{}
	for _, p := range list {
		seconds[id(p)] = p.CPUSeconds
	}
	percent := i.cpu.percent(clusterID+"/"+node, time.Now(), seconds)
	for k := range list {
		list[k].CPU = percent(id(list[k]))
	}
	return list, nil
}

func (i *Inspector) Network(ctx context.Context, clusterID, node string) (domain.Network, error) {
	target, err := i.targets.Resolve(clusterID)
	if err != nil {
		return domain.Network{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, i.timeout)
	defer cancel()
	return i.reader.Network(ctx, target, node)
}

func (i *Inspector) BlockDevices(ctx context.Context, clusterID, node string) ([]domain.BlockDevice, error) {
	target, err := i.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, i.timeout)
	defer cancel()
	return i.reader.BlockDevices(ctx, target, node)
}

// Shells returns the paths of the shells inside a running container in order of preference. It runs no
// command in the container; it looks at the file system through the node.
func (i *Inspector) Shells(ctx context.Context, clusterID, node, runtimeID string) ([]string, error) {
	target, err := i.targets.Resolve(clusterID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, i.timeout)
	defer cancel()
	// The root is requested too, so that a stopped container is not taken for one without a shell.
	if _, err := i.reader.ContainerFiles(ctx, target, node, runtimeID, "/"); err != nil {
		if domain.CodeOf(err) == domain.CodeNotFound {
			return nil, domain.NewError(domain.CodeNotFound, "The container is no longer running. Refresh the list", err)
		}
		return nil, err
	}
	where := map[string]string{}
	for _, dir := range shellDirs {
		names, err := i.reader.ContainerFiles(ctx, target, node, runtimeID, dir)
		if err != nil && domain.CodeOf(err) != domain.CodeNotFound {
			return nil, err
		}
		for _, name := range names {
			if _, ok := where[name]; !ok {
				where[name] = path.Join(dir, name)
			}
		}
	}
	found := []string{}
	for _, name := range domain.Shells {
		if p, ok := where[name]; ok {
			found = append(found, p)
		}
	}
	return found, nil
}

// Browse reads the entries if the path is a directory, or the beginning if it is a file. It follows symbolic
// links.
func (i *Inspector) Browse(ctx context.Context, clusterID, node, name string) (domain.FileView, error) {
	target, err := i.targets.Resolve(clusterID)
	if err != nil {
		return domain.FileView{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, i.timeout)
	defer cancel()
	name = path.Clean("/" + name)
	for range maxLinkHops {
		self, entries, err := i.reader.ListFiles(ctx, target, node, name)
		if err != nil {
			return domain.FileView{}, err
		}
		switch {
		case self.Dir:
			return domain.FileView{Path: name, Dir: true, Entries: entries}, nil
		case self.Link != "":
			if name = path.Join(path.Dir(name), self.Link); path.IsAbs(self.Link) {
				name = path.Clean(self.Link)
			}
		default:
			raw, err := i.reader.ReadFile(ctx, target, node, name, fileViewLimit+1)
			if err != nil {
				return domain.FileView{}, err
			}
			return fileView(name, raw), nil
		}
	}
	return domain.FileView{}, domain.NewError(domain.CodeInvalid, "Symbolic link loop: "+name, nil)
}

func fileView(name string, raw []byte) domain.FileView {
	view := domain.FileView{Path: name, Entries: []domain.File{}, Truncated: len(raw) > fileViewLimit}
	raw = raw[:min(len(raw), fileViewLimit)]
	for _, b := range raw {
		if b == 0 {
			view.Binary = true
			return view
		}
	}
	view.Content = string(raw)
	return view
}
