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

package svcmgr

// MockServiceManager is a mock implementation of ServiceManager for testing
type MockServiceManager struct {
	EnableFunc  func(serviceName string) error
	RestartFunc func(serviceName string) error
	StartFunc   func(serviceName string) error

	// Track calls for verification
	EnableCalls  []string
	RestartCalls []string
	StartCalls   []string
}

// Enable calls the mock function if provided, otherwise returns nil
func (m *MockServiceManager) Enable(serviceName string) error {
	m.EnableCalls = append(m.EnableCalls, serviceName)
	if m.EnableFunc != nil {
		return m.EnableFunc(serviceName)
	}
	return nil
}

// Restart calls the mock function if provided, otherwise returns nil
func (m *MockServiceManager) Restart(serviceName string) error {
	m.RestartCalls = append(m.RestartCalls, serviceName)
	if m.RestartFunc != nil {
		return m.RestartFunc(serviceName)
	}
	return nil
}

// Start calls the mock function if provided, otherwise returns nil
func (m *MockServiceManager) Start(serviceName string) error {
	m.StartCalls = append(m.StartCalls, serviceName)
	if m.StartFunc != nil {
		return m.StartFunc(serviceName)
	}
	return nil
}
