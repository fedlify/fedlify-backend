package domain

import "testing"

func TestDefaultModuleCatalogDeepCopy(t *testing.T) {
	catalog := DefaultModuleCatalog()
	if len(catalog) != 6 {
		t.Fatalf("expected 6 module categories, got %d", len(catalog))
	}
	clinical := catalog[ModuleCategoryClinical]
	if len(clinical) == 0 {
		t.Fatalf("expected clinical modules to be seeded")
	}
	if clinical[0].Key == "" || clinical[0].Name == "" {
		t.Fatalf("expected seeded module metadata")
	}
	catalog[ModuleCategoryClinical][0].Capabilities[0] = "mutated"
	fresh := DefaultModuleCatalog()
	if fresh[ModuleCategoryClinical][0].Capabilities[0] == "mutated" {
		t.Fatalf("expected deep copy to protect default catalog")
	}
}

func TestModuleCatalogCloneHandlesEmpty(t *testing.T) {
	source := ModuleCatalog{ModuleCategoryAnalytics: nil}
	clone := source.Clone()
	if _, ok := clone[ModuleCategoryAnalytics]; !ok {
		t.Fatalf("expected analytics category present even if nil slice")
	}
}
