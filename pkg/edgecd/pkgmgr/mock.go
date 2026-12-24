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

package pkgmgr

// MockPackageManager is a mock implementation of PackageManager for testing
type MockPackageManager struct {
	UpdateFunc  func() error
	InstallFunc func(packages []string) error
	UpgradeFunc func(packages []string) error
}

// Update calls the mock UpdateFunc if set, otherwise returns nil
func (m *MockPackageManager) Update() error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc()
	}
	return nil
}

// Install calls the mock InstallFunc if set, otherwise returns nil
func (m *MockPackageManager) Install(packages []string) error {
	if m.InstallFunc != nil {
		return m.InstallFunc(packages)
	}
	return nil
}

// Upgrade calls the mock UpgradeFunc if set, otherwise returns nil
func (m *MockPackageManager) Upgrade(packages []string) error {
	if m.UpgradeFunc != nil {
		return m.UpgradeFunc(packages)
	}
	return nil
}
