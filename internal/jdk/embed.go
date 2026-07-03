package jdk

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// jdkCompressedData holds the platform-specific compressed JDK tarball.
// Set by per-platform embed_*.go init() functions.
var jdkCompressedData []byte

var (
	extractedDirs   = make(map[string]error)
	extractedDirsMu sync.Mutex
)

// ExtractJDK extracts the embedded JDK tarball to targetDir.
// It strips the first path component and flattens macOS .app bundle structure,
// so the result is always targetDir/bin/java (or .exe on Windows).
// Safe to call multiple times with the same targetDir — extraction happens only once per directory.
func ExtractJDK(targetDir string) error {
	extractedDirsMu.Lock()
	if err, ok := extractedDirs[targetDir]; ok {
		extractedDirsMu.Unlock()
		return err
	}
	extractedDirsMu.Unlock()

	err := extractTarGz(jdkCompressedData, targetDir)

	extractedDirsMu.Lock()
	extractedDirs[targetDir] = err
	extractedDirsMu.Unlock()

	return err
}

// IsEmbedded returns true if JDK data is embedded for the current platform.
func IsEmbedded() bool {
	return len(jdkCompressedData) > 0
}

func extractTarGz(data []byte, targetDir string) error {
	if len(data) == 0 {
		return fmt.Errorf("no embedded JDK data for platform %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	gr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar entry: %w", err)
		}

		// Strip the first path component (e.g. "jdk-25.0.3+7-jre/..." → "...")
		// and flatten macOS .app bundle: "Contents/Home/..." → "..."
		cleanName := stripAndFlatten(hdr.Name)
		if cleanName == "" {
			continue
		}

		targetPath := filepath.Join(targetDir, cleanName)

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", targetPath, err)
			}

		case tar.TypeReg:
			// Ensure parent directory exists
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("failed to create parent dir for %s: %w", targetPath, err)
			}

			f, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return fmt.Errorf("failed to create file %s: %w", targetPath, err)
			}

			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return fmt.Errorf("failed to write file %s: %w", targetPath, err)
			}
			f.Close()

		case tar.TypeSymlink:
			// Skip symlinks for now — they're typically relative and may break after flattening
			continue

		default:
			// Skip unknown types (devices, fifos, etc.)
			continue
		}
	}

	return nil
}

// stripAndFlatten strips the first path component and flattens macOS Contents/Home prefix.
// "jdk-25.0.3+7-jre/Contents/Home/bin/java" → "bin/java"
// "jdk-25.0.3+7-jre/Contents/MacOS/libjli.dylib" → "MacOS/libjli.dylib"
// "jdk-25.0.3+7-jre/Contents/Info.plist" → "Info.plist"
func stripAndFlatten(path string) string {
	// Strip first component
	idx := strings.Index(path, "/")
	if idx < 0 {
		return "" // top-level directory entry, skip it
	}
	rest := path[idx+1:]

	// Flatten Contents/Home → contents go to root
	if strings.HasPrefix(rest, "Contents/Home/") {
		return rest[len("Contents/Home/"):]
	}

	// Keep Contents/MacOS, Contents/Info.plist, etc. at top level
	if strings.HasPrefix(rest, "Contents/") {
		return rest[len("Contents/"):]
	}

	// Non-macOS structure: just use as-is
	return rest
}
