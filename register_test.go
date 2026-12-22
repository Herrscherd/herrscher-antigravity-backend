package antigravity

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func registered(t *testing.T) contracts.Plugin {
	t.Helper()
	plugins := contracts.Default.Backends()
	for index := range plugins {
		if plugins[index].Manifest.Kind == "antigravity" {
			return plugins[index]
		}
	}
	t.Fatal("antigravity is not registered")
	return contracts.Plugin{}
}

func TestFactoryLeavesTheEffortToAgy(t *testing.T) {
	cases := []struct{ setting, want string }{{"", ""}, {"low", "low"}, {" High ", "high"}, {"newest", "newest"}}
	for _, tc := range cases {
		backend, err := registered(t).Backend(t.Context(), contracts.PluginConfig{Settings: map[string]string{"effort": tc.setting}})
		if err != nil {
			t.Fatalf("effort %q: %v", tc.setting, err)
		}
		turns, ok := backend.(*responder)
		if !ok || turns.effort != tc.want {
			t.Fatalf("effort %q: backend = %+v, want effort %q", tc.setting, backend, tc.want)
		}
	}
}

func TestFactoryResumesThePersistedConversation(t *testing.T) {
	backend, err := registered(t).Backend(t.Context(), contracts.PluginConfig{Settings: map[string]string{"resume": "conv-3"}})
	if err != nil {
		t.Fatal(err)
	}
	aware, ok := backend.(contracts.ResumeAware)
	if !ok || aware.ResumeToken() != "conv-3" {
		t.Fatal("factory dropped the persisted conversation")
	}
}

func TestManifestDeclaresDisplayIdentity(t *testing.T) {
	for _, p := range contracts.Default.Backends() {
		if p.Manifest.Kind != "antigravity" {
			continue
		}
		if p.Manifest.DisplayName != "Antigravity" || p.Manifest.Logo != "antigravity" {
			t.Fatalf("display identity = %q/%q, want Antigravity/antigravity", p.Manifest.DisplayName, p.Manifest.Logo)
		}
		return
	}
	t.Fatal("antigravity did not self-register into contracts.Default")
}
