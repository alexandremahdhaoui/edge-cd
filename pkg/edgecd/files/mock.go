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

package files

import "github.com/alexandremahdhaoui/edge-cd/pkg/userconfig"

// MockFileReconciler is a mock implementation of FileReconciler for testing.
type MockFileReconciler struct {
	ReconcileFilesFunc func(configRepoPath, configPath string, files []userconfig.FileSpec) (*ReconcileResult, error)
}

// ReconcileFiles calls the mock function if set, otherwise returns empty result.
func (m *MockFileReconciler) ReconcileFiles(configRepoPath, configPath string, files []userconfig.FileSpec) (*ReconcileResult, error) {
	if m.ReconcileFilesFunc != nil {
		return m.ReconcileFilesFunc(configRepoPath, configPath, files)
	}
	return &ReconcileResult{
		ServicesToRestart: []string{},
		RequiresReboot:    false,
	}, nil
}
