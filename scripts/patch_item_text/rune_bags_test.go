// Unit tests for rune bag SWF rename logic (Task 2): exact ID match, idempotency, and unexpected text rejection.
package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRuneBagPatchIdempotentAndExact(t *testing.T) {
	mainPath := filepath.Join("..", "..", flashMainFile)
	stored, err := os.ReadFile(mainPath)
	if err != nil {
		t.Skipf("main SWF not present: %v", err)
	}
	raw := maskMainFile(stored)
	body, err := unpackSWF(raw)
	if err != nil {
		t.Fatalf("unpack main SWF: %v", err)
	}
	once, err := patchRuneBagNames(body)
	if err != nil {
		t.Fatalf("first patchRuneBagNames failed: %v", err)
	}
	twice, err := patchRuneBagNames(once)
	if err != nil {
		t.Fatalf("second patchRuneBagNames failed: %v", err)
	}
	if string(once) != string(twice) {
		t.Fatal("patchRuneBagNames is not idempotent")
	}
}

func TestRuneBagDescriptionPatchIdempotent(t *testing.T) {
	chPath := filepath.Join("..", "..", flashTextFile)
	raw, err := os.ReadFile(chPath)
	if err != nil {
		t.Skipf("ChFields SWF not present: %v", err)
	}
	body, err := unpackSWF(raw)
	if err != nil {
		t.Fatalf("unpack ChFields SWF: %v", err)
	}
	once, err := patchRuneBagDescriptions(body)
	if err != nil {
		t.Fatalf("first patchRuneBagDescriptions failed: %v", err)
	}
	twice, err := patchRuneBagDescriptions(once)
	if err != nil {
		t.Fatalf("second patchRuneBagDescriptions failed: %v", err)
	}
	if string(once) != string(twice) {
		t.Fatal("patchRuneBagDescriptions is not idempotent")
	}
}

func TestRuneBagRejectsUnexpectedName(t *testing.T) {
	saved := runeBagRenames[0]
	defer func() { runeBagRenames[0] = saved }()
	runeBagRenames[0].oldName = "NON_EXISTENT_OLD"
	runeBagRenames[0].newName = "NON_EXISTENT_NEW"

	mainPath := filepath.Join("..", "..", flashMainFile)
	stored, err := os.ReadFile(mainPath)
	if err != nil {
		t.Skipf("main SWF not present: %v", err)
	}
	body, err := unpackSWF(maskMainFile(stored))
	if err != nil {
		t.Fatalf("unpack: %v", err)
	}
	if _, err := patchRuneBagNames(body); err == nil {
		t.Fatal("expected error for unexpected rune bag name")
	}
}
