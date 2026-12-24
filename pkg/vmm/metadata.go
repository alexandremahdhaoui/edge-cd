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

package vmm

// VMMetadata holds information about a virtual machine
type VMMetadata struct {
	Name          string   // VM domain name in libvirt (e.g., "e2e-target-abc123")
	IP            string   // IP address assigned to VM (e.g., "192.168.1.100")
	DomainXML     string   // Complete libvirt domain XML (for recovery/debugging)
	SSHPort       int      // SSH port if non-standard
	MemoryMB      uint     // Memory allocated to VM
	VCPUs         uint     // Number of virtual CPUs
	CreatedFiles  []string // List of created files (disk, ISO, etc.) for audit and cleanup
}
