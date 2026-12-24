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

package git

// MockRepoManager is a mock implementation of RepoManager for testing
type MockRepoManager struct {
	CloneRepoFunc        func(url, branch, destPath string, sparseCheckoutPaths []string) error
	SyncRepoFunc         func(repoPath, branch string, sparseCheckoutPaths []string) error
	GetCurrentCommitFunc func(repoPath string) (string, error)
	GetCommitDiffFunc    func(repoPath, oldCommit, newCommit string) ([]string, error)
}

// CloneRepo delegates to CloneRepoFunc if set
func (m *MockRepoManager) CloneRepo(url, branch, destPath string, sparseCheckoutPaths []string) error {
	if m.CloneRepoFunc != nil {
		return m.CloneRepoFunc(url, branch, destPath, sparseCheckoutPaths)
	}
	return nil
}

// SyncRepo delegates to SyncRepoFunc if set
func (m *MockRepoManager) SyncRepo(repoPath, branch string, sparseCheckoutPaths []string) error {
	if m.SyncRepoFunc != nil {
		return m.SyncRepoFunc(repoPath, branch, sparseCheckoutPaths)
	}
	return nil
}

// GetCurrentCommit delegates to GetCurrentCommitFunc if set
func (m *MockRepoManager) GetCurrentCommit(repoPath string) (string, error) {
	if m.GetCurrentCommitFunc != nil {
		return m.GetCurrentCommitFunc(repoPath)
	}
	return "mock-commit-hash", nil
}

// GetCommitDiff delegates to GetCommitDiffFunc if set
func (m *MockRepoManager) GetCommitDiff(repoPath, oldCommit, newCommit string) ([]string, error) {
	if m.GetCommitDiffFunc != nil {
		return m.GetCommitDiffFunc(repoPath, oldCommit, newCommit)
	}
	return []string{}, nil
}
