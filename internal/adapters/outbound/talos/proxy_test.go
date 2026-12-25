package talos

import (
	"os"
	"strings"
	"testing"

	"gantry/internal/domain"
)

func TestProxyConfig(t *testing.T) {
	proxy := domain.Proxy{HTTP: "http://p:1", HTTPS: "http://p:2", NoProxy: "a,.svc"}
	base := "version: v1alpha1 # keep this\nmachine:\n    type: worker\n"
	env := base + "    env:\n        HTTP_PROXY: http://old\n        GRPC: \"1\"\n"
	documentEnv := base + "---\napiVersion: v1alpha1\nkind: EnvironmentConfig\nvariables:\n    https_proxy: http://eski\n---\napiVersion: v1alpha1\nkind: HostnameConfig\nhostname: x\n"
	var e ProxyConfig
	for name, content := range map[string]string{"empty": base, "machine.env": env, "document": documentEnv} {
		t.Run(name, func(t *testing.T) {
			out, err := e.WriteProxy([]byte(content), proxy)
			if err != nil {
				t.Fatal(err)
			}
			got, _, err := e.ReadProxy(out)
			if err != nil || got != proxy {
				t.Fatalf("%+v %v\n%s", got, err, out)
			}
			if strings.Contains(string(out), "old") || !strings.Contains(string(out), "# keep this") {
				t.Fatalf("%s", out)
			}
			if name == "machine.env" && (strings.Contains(string(out), "EnvironmentConfig") || !strings.Contains(string(out), "GRPC")) {
				t.Fatalf("%s", out)
			}
			if again, _ := e.WriteProxy(out, proxy); string(again) != string(out) {
				t.Fatalf("the same value changed the configuration:\n%s\n---\n%s", out, again)
			}
			cleared, err := e.WriteProxy(out, domain.Proxy{})
			if err != nil || strings.Contains(string(cleared), "proxy") || strings.Contains(string(cleared), "EnvironmentConfig") {
				t.Fatalf("%s %v", cleared, err)
			}
		})
	}
	// An unchanged configuration stays exactly as it is.
	if out, err := e.WriteProxy([]byte(documentEnv), domain.Proxy{HTTPS: "http://old"}); err != nil || strings.Count(string(out), "---") != 2 || !strings.Contains(string(out), "hostname: x") {
		t.Fatalf("%s %v", out, err)
	}
}

// TestProxySuggestions derives the networks from the real configuration given by TALOS_TEST_MACHINECONFIG.
func TestProxySuggestions(t *testing.T) {
	path := os.Getenv("TALOS_TEST_MACHINECONFIG")
	if path == "" {
		t.Skip("TALOS_TEST_MACHINECONFIG is not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, networks, err := ProxyConfig{}.ReadProxy(raw)
	if err != nil || !strings.Contains(strings.Join(networks, " "), "10.244.0.0/16 10.96.0.0/12 .svc .cluster.local") {
		t.Fatal(networks, err)
	}
}
