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

package provision_test

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexandremahdhaoui/edge-cd/pkg/edgectl/provision"
)

func TestReadLocalConfig(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "read-local-config-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configContent := "hello: world"
	configSpec := "config.yaml"

	if err := ioutil.WriteFile(filepath.Join(tmpDir, configSpec), []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	t.Run("should read local config file", func(t *testing.T) {
		content, err := provision.ReadLocalConfig(tmpDir, configSpec)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		if content != configContent {
			t.Errorf("expected content '%s', got '%s'", configContent, content)
		}
	})

	t.Run("should return an error if file does not exist", func(t *testing.T) {
		_, err := provision.ReadLocalConfig(tmpDir, "nonexistent.yaml")
		if err == nil {
			t.Error("expected an error, got nil")
		}
	})
}