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

package lock

import (
	"errors"
	"fmt"
	"strings"

	"github.com/alexandremahdhaoui/edge-cd/pkg/execcontext"
	"github.com/alexandremahdhaoui/edge-cd/pkg/ssh"
	"github.com/alexandremahdhaoui/tooling/pkg/flaterrors"
)

const (
	lockFilePath = "/tmp/edgectl.lock"
)

var (
	// ErrLockHeld is returned when an attempt is made to acquire a lock that is already held.
	ErrLockHeld      = fmt.Errorf("lock already held at %s", lockFilePath)
	errAcquireLock   = errors.New("failed to acquire lock")
	errReleaseLock   = errors.New("failed to release lock")
)

// Acquire attempts to acquire a remote file-based lock.
// It returns ErrLockHeld if the lock is already held.
func Acquire(execCtx execcontext.Context, runner ssh.Runner) error {
	_, stderr, err := runner.Run(execCtx, "mkdir", lockFilePath)
	if err != nil {
		if strings.Contains(stderr, "File exists") || strings.Contains(stderr, "cannot create directory") {
			return ErrLockHeld
		}
		return flaterrors.Join(err, errAcquireLock)
	}
	return nil
}

// Release attempts to release a remote file-based lock.
// It succeeds even if the lock does not exist.
func Release(execCtx execcontext.Context, runner ssh.Runner) error {
	_, stderr, err := runner.Run(execCtx, "rmdir", lockFilePath) // Capture stderr
	if err != nil {
		// If the directory doesn't exist, it's already released, so we don't treat it as an error.
		if strings.Contains(stderr, "No such file or directory") || strings.Contains(stderr, "not a directory") {
			return nil
		}
		return flaterrors.Join(err, errReleaseLock)
	}
	return nil
}
