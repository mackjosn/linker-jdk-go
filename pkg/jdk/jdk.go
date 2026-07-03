// Package jdk provides an embedded JDK/JRE that is extracted on first use.
//
// Usage:
//
//	javaPath, err := jdk.Ensure("/path/to/extract/dir")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	cmd := exec.Command(javaPath, "-version")
//	...
//
// On first call, Ensure extracts the embedded JDK tarball to the given directory
// and returns the path to the java executable. Subsequent calls return immediately.
// If no embedded JDK is available for the current platform, it falls back to
// searching the system PATH.
package jdk

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/mackjosn/linker-jdk-go/internal/jdk"
)

// Ensure extracts the embedded JDK to targetDir if not already present.
// Returns the absolute path to the java executable.
//
// The extraction flattens the JDK directory structure so that:
//   - macOS:   targetDir/bin/java
//   - Windows: targetDir/bin/java.exe
//   - Linux:   targetDir/bin/java
//
// If targetDir is empty, os.TempDir() is used.
// If no embedded JDK exists for the current platform, falls back to exec.LookPath("java").
func Ensure(targetDir string) (string, error) {
	if targetDir == "" {
		targetDir = filepath.Join(os.TempDir(), "linker-jdk")
	}

	javaName := "java"
	if runtime.GOOS == "windows" {
		javaName = "java.exe"
	}

	javaPath := filepath.Join(targetDir, "bin", javaName)

	// Already extracted? Return immediately.
	if fi, err := os.Stat(javaPath); err == nil && fi.Mode().IsRegular() {
		return javaPath, nil
	}

	// Check if embedded data is available
	if !jdk.IsEmbedded() {
		// Fall back to system PATH
		if p, err := exec.LookPath(javaName); err == nil {
			return p, nil
		}
		return "", fmt.Errorf("no embedded JDK for %s/%s, and java not found in PATH", runtime.GOOS, runtime.GOARCH)
	}

	// Extract from embedded tarball
	if err := jdk.ExtractJDK(targetDir); err != nil {
		// Try fallback even if extraction failed
		if p, err2 := exec.LookPath(javaName); err2 == nil {
			return p, nil
		}
		return "", fmt.Errorf("failed to extract JDK: %w", err)
	}

	// Ensure bin/* are executable on Unix
	if runtime.GOOS != "windows" {
		binDir := filepath.Join(targetDir, "bin")
		if entries, err := os.ReadDir(binDir); err == nil {
			for _, e := range entries {
				fp := filepath.Join(binDir, e.Name())
				info, _ := e.Info()
				if info != nil && !info.IsDir() {
					_ = os.Chmod(fp, 0755)
				}
			}
		}
	}

	// Verify extraction
	if _, err := os.Stat(javaPath); err != nil {
		return "", fmt.Errorf("JDK extracted but java binary not found at %s", javaPath)
	}

	return javaPath, nil
}

// VersionInfo holds JDK version information.
type VersionInfo struct {
	JavaVersion string
	JavaHome    string
}

// GetVersion returns the version information of the embedded JDK.
func GetVersion(targetDir string) (*VersionInfo, error) {
	javaPath, err := Ensure(targetDir)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(javaPath, "-XshowSettings:properties", "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get java version: %w\n%s", err, string(output))
	}

	return &VersionInfo{
		JavaVersion: string(output),
		JavaHome:    filepath.Dir(filepath.Dir(javaPath)),
	}, nil
}
