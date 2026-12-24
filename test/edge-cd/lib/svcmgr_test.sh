#!/bin/sh

# Copyright 2026 Alexandre Mahdhaoui
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -e
set -u

# Source the log.sh for logging functions
. "$(dirname "$0")/../../../cmd/edge-cd/lib/log.sh"

# Define SRC_DIR relative to the test script
SRC_DIR="$(dirname "$0")/../../.."

# General Test Setup
# Create a temporary directory and copy project files
TMP_DIR=$(mktemp -d)
cp -R "${SRC_DIR}/cmd/edge-cd" "${TMP_DIR}/edge-cd"

# Set up config path variables for testing
# CONFIG_PATH is the relative directory path within the config repo
export CONFIG_PATH="."
# CONFIG_REPO_DEST_PATH is where the config repo is located
export CONFIG_REPO_DEST_PATH="${TMP_DIR}/edge-cd"
# CONFIG_SPEC_FILE is the name of the spec file
export CONFIG_SPEC_FILE="config.yaml"
# Set default values that would normally come from edge-cd script
export __DEFAULT_CONFIG_REPO_DEST_PATH="/usr/local/src/edge-cd-config"
export __DEFAULT_CONFIG_SPEC_FILE="spec.yaml"

# Set SRC_DIR for sourced scripts to use the temporary directory
export SRC_DIR="${TMP_DIR}/edge-cd"

# Clean up on exit
trap 'rm -rf "${TMP_DIR}"' EXIT

# Source the library under test
. "${TMP_DIR}/edge-cd/lib/config.sh"
. "${TMP_DIR}/edge-cd/lib/svcmgr.sh"

# Helper function for assertions
assert_equals() {
    expected="$1"
    actual="$2"
    message="$3"
    if [ "$expected" = "$actual" ]; then
        logInfo "PASS: ${message}"
    else
        logErr "FAIL: ${message}"
        logErr "  Expected: '${expected}'"
        logErr "  Actual:   '${actual}'"
        exit 1
    fi
}

assert_empty() {
    actual="$1"
    message="$2"
    if [ -z "$actual" ]; then
        logInfo "PASS: ${message}"
    else
        logErr "FAIL: ${message}"
        logErr "  Expected: (empty)"
        logErr "  Actual:   '$actual'"
        exit 1
    fi
}

assert_not_empty() {
    actual="$1"
    message="$2"
    if [ -n "$actual" ]; then
        logInfo "PASS: ${message}"
    else
        logErr "FAIL: ${message}"
        logErr "  Expected: (not empty)"
        logErr "  Actual:   (empty)"
        exit 1
    fi
}

assert_exit_code() {
    expected_code="$1"
    command="$2"
    message="$3"
    set +e # Disable exit on error for this check
    ( eval "$command" ) > /dev/null 2>&1 # Redirect stdout/stderr to null for this check
    actual_code=$?
    set -e # Re-enable exit on error
    if [ "$expected_code" -eq "$actual_code" ]; then
        logInfo "PASS: ${message} (Exit code: $actual_code)"
    else
        logErr "FAIL: ${message} (Expected exit code: $expected_code, Actual: $actual_code)"
        exit 1
    fi
}

assert_stderr_contains() {
    expected_substring="$1"
    command="$2"
    message="$3"
    set +e
    stderr_output=$( ( eval "$command" ) 2>&1 >/dev/null )
    actual_code=$?
    set -e
    case "$stderr_output" in
        *"$expected_substring"*)
            logInfo "PASS: ${message}"
            ;;
        *)
            logErr "FAIL: ${message}"
            logErr "  Expected stderr to contain: '${expected_substring}'"
            logErr "  Actual stderr: '${stderr_output}'"
            exit 1
            ;;
    esac
}

logInfo "Starting svcmgr.sh unit tests..."

# Task 22: Test __get_svc_mgr_name
logInfo "Running Task 22: Test __get_svc_mgr_name"

# Test Case 22.1: Retrieve service manager name (procd)
echo "serviceManager:
  name: procd" > "$(get_config_spec_abspath)"

ACTUAL_NAME=$(__get_svc_mgr_name)
assert_equals "procd" "${ACTUAL_NAME}" "__get_svc_mgr_name: procd name retrieved"

logInfo "All Task 22 tests completed."

# Task 23: Test __get_svc_mgr_path
logInfo "Running Task 23: Test __get_svc_mgr_path"

# Test Case 23.1: Retrieve service manager path (procd)
echo "serviceManager:
  name: procd" > "$(get_config_spec_abspath)"

ACTUAL_PATH=$(__get_svc_mgr_path)
EXPECTED_PATH="${TMP_DIR}/edge-cd/service-managers/procd"
assert_equals "${EXPECTED_PATH}" "${ACTUAL_PATH}" "__get_svc_mgr_path: procd path retrieved"

logInfo "All Task 23 tests completed."

# Task 24: Test __read_svc_mgr_config
logInfo "Running Task 24: Test __read_svc_mgr_config"

# Test Case 24.1: Read from procd config
echo "serviceManager:
  name: procd" > "$(get_config_spec_abspath)"
mkdir -p "${TMP_DIR}/edge-cd/service-managers/procd"
echo "commands:
  enable:
    - echo
    - enable
  restart:
    - echo
    - restart" > "${TMP_DIR}/edge-cd/service-managers/procd/config.yaml"

ACTUAL_CONFIG=$(__read_svc_mgr_config '.commands.enable')
EXPECTED_CONFIG="- echo
- enable"
assert_equals "${EXPECTED_CONFIG}" "${ACTUAL_CONFIG}" "__read_svc_mgr_config: enable command retrieved"

logInfo "All Task 24 tests completed."

# Task 25: Test restart_service
logInfo "Running Task 25: Test restart_service"

# Test Case 25.1: Restart a service using fake-svc
echo "serviceManager:
  name: fake-svc" > "$(get_config_spec_abspath)"
mkdir -p "${TMP_DIR}/edge-cd/service-managers/fake-svc"
echo "commands:
  restart:
    - echo
    - restart
    - __SERVICE_NAME__" > "${TMP_DIR}/edge-cd/service-managers/fake-svc/config.yaml"

output=$(restart_service "my-app" 2>/dev/null)
assert_equals "restart my-app" "${output}" "restart_service: command executed with service name"

logInfo "All Task 25 tests completed."

# Task 26: Test enable_service
logInfo "Running Task 26: Test enable_service"

# Test Case 26.1: Enable a service using fake-svc
echo "serviceManager:
  name: fake-svc" > "$(get_config_spec_abspath)"
mkdir -p "${TMP_DIR}/edge-cd/service-managers/fake-svc"
echo "commands:
  enable:
    - echo
    - enable
    - __SERVICE_NAME__" > "${TMP_DIR}/edge-cd/service-managers/fake-svc/config.yaml"

output=$(enable_service "my-app" 2>/dev/null)
assert_equals "enable my-app" "${output}" "enable_service: command executed with service name"

logInfo "All Task 26 tests completed."

logInfo "All svcmgr.sh unit tests completed successfully!"
