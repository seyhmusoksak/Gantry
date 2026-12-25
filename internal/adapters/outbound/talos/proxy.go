package talos

import (
	"bytes"
	"strings"

	"github.com/siderolabs/talos/pkg/machinery/config/configloader"
	"github.com/siderolabs/talos/pkg/machinery/config/types/runtime"
	"go.yaml.in/yaml/v3"

	"gantry/internal/domain"
)

// ProxyConfig reads and writes the proxy variables in a machine configuration. Only the relevant YAML
// document is changed so that the rest stays untouched.
type ProxyConfig struct{}

const documentSeparator = "\n---\n"

// proxyVariables lists the lower-case and upper-case spellings of each field; the first one is written.
func proxyVariables(p *domain.Proxy) []struct {
	names []string
	value *string
} {
	return []struct {
		names []string
		value *string
	}{
		{[]string{"http_proxy", "HTTP_PROXY"}, &p.HTTP},
		{[]string{"https_proxy", "HTTPS_PROXY"}, &p.HTTPS},
		{[]string{"no_proxy", "NO_PROXY"}, &p.NoProxy},
	}
}

// ReadProxy returns the proxy in the configuration and the cluster networks that must not go through it.
func (ProxyConfig) ReadProxy(content []byte) (domain.Proxy, []string, error) {
	var p domain.Proxy
	docs, err := parseDocuments(content)
	if err != nil {
		return p, nil, err
	}
	for _, d := range docs {
		vars := d.variables()
		if vars == nil {
			continue
		}
		for _, v := range proxyVariables(&p) {
			for _, name := range v.names {
				if node := child(vars, name); node != nil && node.Value != "" {
					*v.value = node.Value
				}
			}
		}
	}
	var networks []string
	cfg, err := configloader.NewFromBytes(content)
	if err != nil {
		return p, nil, domain.NewError(domain.CodeInvalid, "The machine configuration could not be read", err)
	}
	if n := cfg.K8sNetworkConfig(); n != nil {
		for _, prefix := range append(n.PodCIDRs(), n.ServiceCIDRs()...) {
			networks = append(networks, prefix.String())
		}
		networks = append(networks, ".svc", "."+n.DNSDomain())
	}
	return p, networks, nil
}

// WriteProxy writes the proxy. Empty fields are removed from the configuration.
func (ProxyConfig) WriteProxy(content []byte, p domain.Proxy) ([]byte, error) {
	docs, err := parseDocuments(content)
	if err != nil {
		return nil, err
	}
	target := -1
	for i, d := range docs {
		vars := d.variables()
		if vars == nil {
			continue
		}
		changed := false
		for _, v := range proxyVariables(&p) {
			for _, name := range v.names {
				changed = remove(vars, name) || changed
			}
		}
		docs[i].changed = changed
		if target < 0 || d.kind() == runtime.EnvironmentConfigKind {
			target = i
		}
	}
	if p != (domain.Proxy{}) {
		if target < 0 {
			var root yaml.Node
			if err := yaml.Unmarshal([]byte("apiVersion: v1alpha1\nkind: "+runtime.EnvironmentConfigKind+"\nvariables: {}\n"), &root); err != nil {
				return nil, err
			}
			docs, target = append(docs, document{root: &root}), len(docs)
		}
		vars := docs[target].variables()
		vars.Style = 0
		for _, v := range proxyVariables(&p) {
			if *v.value != "" {
				vars.Content = append(vars.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: v.names[0]}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: *v.value})
			}
		}
		docs[target].changed = true
	}
	var parts []string
	for _, d := range docs {
		if d.changed && d.kind() == runtime.EnvironmentConfigKind && len(d.variables().Content) == 0 {
			continue // A document that becomes empty is not left in the configuration.
		}
		text := strings.Trim(d.text, "\n")
		if d.changed {
			var buf bytes.Buffer
			enc := yaml.NewEncoder(&buf)
			enc.SetIndent(4)
			if err := enc.Encode(d.root); err != nil {
				return nil, domain.NewError(domain.CodeInternal, "The machine configuration could not be written", err)
			}
			text = strings.Trim(buf.String(), "\n")
		}
		parts = append(parts, text)
	}
	out := []byte(strings.Join(parts, documentSeparator) + "\n")
	if bytes.Equal(bytes.TrimSpace(out), bytes.TrimSpace(content)) {
		return content, nil
	}
	return out, nil
}

type document struct {
	text    string
	root    *yaml.Node
	changed bool
}

func parseDocuments(content []byte) ([]document, error) {
	var out []document
	for _, text := range strings.Split("\n"+strings.TrimPrefix(string(content), "---\n"), documentSeparator) {
		var root yaml.Node
		if err := yaml.Unmarshal([]byte(text), &root); err != nil {
			return nil, domain.NewError(domain.CodeInvalid, "The machine configuration could not be read", err)
		}
		if root.Kind == yaml.DocumentNode && len(root.Content) == 1 && root.Content[0].Kind == yaml.MappingNode {
			out = append(out, document{text: text, root: &root})
		}
	}
	return out, nil
}

func (d document) kind() string {
	if k := child(d.root.Content[0], "kind"); k != nil {
		return k.Value
	}
	return ""
}

// variables returns where the environment variables are kept: the EnvironmentConfig document, or machine.env
// in older configurations.
func (d document) variables() *yaml.Node {
	root := d.root.Content[0]
	var vars *yaml.Node
	switch d.kind() {
	case runtime.EnvironmentConfigKind:
		vars = child(root, "variables")
	case "":
		if machine := child(root, "machine"); machine != nil {
			vars = child(machine, "env")
		}
	}
	if vars == nil || vars.Kind != yaml.MappingNode {
		return nil
	}
	return vars
}

func child(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func remove(m *yaml.Node, key string) bool {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i:i], m.Content[i+2:]...)
			return true
		}
	}
	return false
}
