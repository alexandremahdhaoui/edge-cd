// Copyright 2026 Alexandre Mahdhaoui
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// buildEdgectlHelper builds the edgectl binary and returns its path.
// It creates a temporary directory for the binary and cleans it up after the test.
func buildEdgectlHelper(t *testing.T) string {
	t.Helper()

	// Create a temporary directory for the built binary
	tmpDir, err := os.MkdirTemp("", "edgectl-build-")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	t.Cleanup(func() {
		os.RemoveAll(tmpDir)
	})

	binaryPath := filepath.Join(tmpDir, "edgectl")
	cmd := exec.Command("go", "build", "-o", binaryPath, "../../../cmd/edgectl")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build edgectl binary: %v", err)
	}

	return binaryPath
}

func TestBuildHelper(t *testing.T) {
	binaryPath := buildEdgectlHelper(t)

	// Assert that the binary file exists
	info, err := os.Stat(binaryPath)
	if err != nil {
		t.Fatalf("Failed to stat binary at %s: %v", binaryPath, err)
	}
	if info.IsDir() {
		t.Fatalf("Expected %s to be a file, but it's a directory", binaryPath)
	}
	if info.Mode().Perm()&0o111 == 0 { // Check for execute permissions
		t.Fatalf("Expected binary at %s to be executable, but it is not", binaryPath)
	}
}

