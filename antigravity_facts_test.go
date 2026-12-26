package antigravity

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func registeredAntigravityPlugin(t *testing.T) contracts.Plugin {
	t.Helper()
	plugins := contracts.Default.Plugins()
	for index := range plugins {
		if plugins[index].Manifest.Kind == "antigravity" {
			return plugins[index]
		}
	}
	t.Fatalf("the antigravity plugin is not registered")
	return contracts.Plugin{}
}

func TestAntigravityManifestDeclaresItsMakerAndAccess(t *testing.T) {
	manifest := registeredAntigravityPlugin(t).Manifest
	if manifest.Maker != "Google" || manifest.Access != contracts.AccessSubscription {
		t.Fatalf("maker %q, access %q; want Google, subscription", manifest.Maker, manifest.Access)
	}
}

func TestAntigravityManifestAndCatalogPassTheContractChecks(t *testing.T) {
	plugin := registeredAntigravityPlugin(t)
	if err := contracts.ValidateManifestFacts(plugin.Manifest); err != nil {
		t.Fatalf("manifest refused: %v", err)
	}
	model, ok := parseModelLine("gemini-3-pro\tGemini 3 Pro")
	if !ok {
		t.Fatalf("the fixture model line is not parsed")
	}
	if err := contracts.ValidateModelTexts(plugin.Catalog, []contracts.ModelSpec{model}); err != nil {
		t.Fatalf("model texts refused by the real catalog: %v", err)
	}
}

func TestAntigravityModelsCarryNoInventedText(t *testing.T) {
	model, ok := parseModelLine("gemini-3-pro\tGemini 3 Pro")
	if !ok {
		t.Fatalf("the fixture model line is not parsed")
	}
	if model.Description != "" || model.Role != "" {
		t.Fatalf("%s: description %q, role %q; want none", model.ID, model.Description, model.Role)
	}
}
