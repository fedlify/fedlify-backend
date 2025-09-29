package domain_test

import (
	"testing"

	"github.com/fedlify/fedlify-backend/services/ehr/internal/domain"
)

func TestDefaultModuleBlueprintCatalogDeepCopy(t *testing.T) {
	catalog := domain.DefaultModuleBlueprintCatalog()
	clinical := catalog[domain.ModuleCategoryClinical]
	if len(clinical) == 0 {
		t.Fatalf("expected clinical blueprints to be seeded")
	}
	clinical[0].Entities[0].Name = "mutated"
	fresh := domain.DefaultModuleBlueprintCatalog()
	if fresh[domain.ModuleCategoryClinical][0].Entities[0].Name == "mutated" {
		t.Fatalf("expected deep copy of module blueprints")
	}
}

func TestModuleBlueprintCoverage(t *testing.T) {
	catalog := domain.DefaultModuleBlueprintCatalog()
	for category, modules := range domain.DefaultModuleCatalog() {
		blueprints := catalog[category]
		if len(blueprints) != len(modules) {
			t.Fatalf("expected blueprint count %d for category %s, got %d", len(modules), category, len(blueprints))
		}
		for _, module := range modules {
			blueprint, ok := catalog.FindByKey(module.Key)
			if !ok {
				t.Fatalf("missing blueprint for module %s", module.Key)
			}
			if len(blueprint.Entities) == 0 {
				t.Fatalf("expected blueprint for %s to define entities", module.Key)
			}
			if len(blueprint.Services) == 0 {
				t.Fatalf("expected blueprint for %s to define services", module.Key)
			}
		}
	}
}

func TestModuleBlueprintFindByKeyReturnsCopy(t *testing.T) {
	catalog := domain.DefaultModuleBlueprintCatalog()
	blueprint, ok := catalog.FindByKey("mychart")
	if !ok {
		t.Fatalf("expected blueprint for mychart")
	}
	blueprint.Entities[0].Name = "mutated"
	refreshed, _ := catalog.FindByKey("mychart")
	if refreshed.Entities[0].Name == "mutated" {
		t.Fatalf("expected find by key to deep copy result")
	}
}
