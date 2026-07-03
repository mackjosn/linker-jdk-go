package jdk

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEnsure(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "linker-jdk-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	javaPath, err := Ensure(tmpDir)
	if err != nil {
		t.Fatalf("Ensure failed: %v", err)
	}

	// Verify the file exists
	if _, err := os.Stat(javaPath); err != nil {
		t.Fatalf("java not found at %s: %v", javaPath, err)
	}

	// Verify java works
	cmd := exec.Command(javaPath, "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("java -version failed: %v\n%s", err, string(output))
	}
	t.Logf("java -version: %s", string(output))

	// Test idempotency — second call should return immediately
	javaPath2, err := Ensure(tmpDir)
	if err != nil {
		t.Fatalf("second Ensure failed: %v", err)
	}
	if javaPath != javaPath2 {
		t.Fatalf("paths differ: %s vs %s", javaPath, javaPath2)
	}
}

func TestExtractedStructure(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "linker-jdk-test-struct")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	javaPath, err := Ensure(tmpDir)
	if err != nil {
		t.Fatalf("Ensure failed: %v", err)
	}

	// Check expected structure
	expectedJava := filepath.Join(tmpDir, "bin", "java")
	if javaPath != expectedJava {
		t.Errorf("expected java at %s, got %s", expectedJava, javaPath)
	}

	// Check key paths exist
	for _, p := range []string{
		"bin/java",
		"bin/keytool",
		"lib",
		"release",
	} {
		fp := filepath.Join(tmpDir, p)
		if _, err := os.Stat(fp); err != nil {
			t.Errorf("expected %s to exist: %v", fp, err)
		}
	}
}
