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

package gitserver

import (
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexandremahdhaoui/edge-cd/pkg/cloudinit"
	"github.com/alexandremahdhaoui/edge-cd/pkg/execcontext"
	"github.com/alexandremahdhaoui/edge-cd/pkg/ssh"
	"github.com/alexandremahdhaoui/edge-cd/pkg/vmm"
	"github.com/alexandremahdhaoui/tooling/pkg/flaterrors"
)

var (
	errInitDirectories         = errors.New("failed to initialize directories")
	errInitVM                  = errors.New("failed to initialize VM")
	errCreateVMM               = errors.New("failed to create VMM")
	errCreateVM                = errors.New("failed to create VM")
	errVMIPNotAvailable        = errors.New("VM created but IP address not available")
	errCreateSSHClient         = errors.New("failed to create ssh client for initAndPushRepo")
	errGitServerNotReady       = errors.New("git server did not become ready in time")
	errUnsupportedRepoSource   = errors.New("unsupported repo source type")
	errInitPushRepo            = errors.New("failed to init and push repo")
	errDestroyVM               = errors.New("failed to destroy VM")
	errCloseVMM                = errors.New("failed to close VMM connection")
	errRemoveTempDir           = errors.New("failed to remove temp dir")
	errGenerateSSHKey          = errors.New("failed to generate SSH key pair for Git server VM")
	errSetSSHKeyPerms          = errors.New("failed to set permissions on Git server VM SSH private key")
	errReadSSHPubKey           = errors.New("failed to read Git server VM SSH public key")
	errInitBareRepo            = errors.New("failed to initialize bare repository on Git server")
	errCreateTempRepoDir       = errors.New("failed to create temp local repo dir")
	errCopyRepo                = errors.New("failed to copy repo")
	errGitInit                 = errors.New("failed to git init local repo")
	errGitConfig               = errors.New("failed to configure git")
	errGitAdd                  = errors.New("failed to git add")
	errGitCommit               = errors.New("failed to git commit")
	errAddGitRemote            = errors.New("failed to add git remote")
	errPushRepo                = errors.New("failed to push repo to server")
)

type SourceType int

const (
	LocalSource SourceType = iota
	GitUrlSource
)

type Source struct {
	Type      SourceType
	LocalPath string
	GitUrl    string
}

type Repo struct {
	Name   string
	Source Source
}

type Server struct {
	name           string
	ServerAddr     string
	SSHPort        int
	AuthorizedKeys []string
	BaseDir        string
	Repo           []Repo
	clientKeyPath  string

	// -- VM related fields
	vmm            *vmm.VMM
	vmConfig       vmm.VMConfig
	vmIPAddress    string
	vmMetadata     *vmm.VMMetadata   // Metadata from CreateVM (for Status() method)
	tempDir        string            // Temporary directory for SSH keys and other temporary files
	imageQCOW2Path string            // Path to the base QCOW2 image for the VM
	gitSSHUrls     map[string]string // Repository name -> SSH URL mapping

	authorizedKeysFile string
	buildDir           string
	gitDir             string
}

func NewServer(baseDir, imageQCOW2Path string, repo []Repo) *Server {
	return &Server{
		name:           fmt.Sprintf("gitserver-%d", time.Now().UnixNano()),
		ServerAddr:     "localhost",
		SSHPort:        22,
		AuthorizedKeys: []string{},
		BaseDir:        baseDir,
		Repo:           repo,
		tempDir:        baseDir,
		imageQCOW2Path: imageQCOW2Path,
		gitSSHUrls:     make(map[string]string),
	}
}

// Run creates and starts the git server VM.
// Accepts context for cancellation support.
// After successful Run(), call Status() to get complete server information.
func (s *Server) Run(
	execCtx execcontext.Context,
) error {
	// Initialize base directories first
	if err := s.init(); err != nil {
		return flaterrors.Join(err, errInitDirectories)
	}

	if err := s.initVM(); err != nil {
		return flaterrors.Join(err, errInitVM)
	}

	var err error
	s.vmm, err = vmm.NewVMM(vmm.WithBaseDir(s.tempDir))
	if err != nil {
		return flaterrors.Join(err, errCreateVMM)
	}

	// Create VM and get metadata
	metadata, err := s.vmm.CreateVM(s.vmConfig)
	if err != nil {
		return flaterrors.Join(err, errCreateVM)
	}

	// Store metadata for Status() method
	s.vmMetadata = metadata

	// Use metadata from CreateVM
	s.vmIPAddress = metadata.IP
	if s.vmIPAddress == "" {
		return errVMIPNotAvailable
	}
	s.ServerAddr = s.vmIPAddress

	if len(s.Repo) > 0 {
		sshClient, err := s.sshClient()
		if err != nil {
			return flaterrors.Join(err, errCreateSSHClient)
		}

		for _, repo := range s.Repo {
			if repo.Source.Type != LocalSource {
				return flaterrors.Join(fmt.Errorf("repoName=%s", repo.Name), errUnsupportedRepoSource)
			}
			if err := s.initAndPushRepo(execCtx, sshClient, repo.Name, repo.Source.LocalPath); err != nil {
				return flaterrors.Join(err, fmt.Errorf("repoName=%s", repo.Name), errInitPushRepo)
			}

			// Build GitSSHURLs as repos are created
			// Format: ssh://git@<IP>:<port>/srv/git/<repoName>.git
			repoURL := fmt.Sprintf(
				"ssh://git@%s:%d/srv/git/%s.git",
				s.vmIPAddress,
				s.SSHPort,
				repo.Name,
			)
			s.gitSSHUrls[repo.Name] = repoURL
		}
	}

	return nil
}

// Status returns complete information about the git server.
// This is the ONLY public method to query server state.
// Returns nil if the server has not been successfully started (Run() not called).
func (s *Server) Status() *Status {
	if s.vmMetadata == nil {
		return nil
	}

	return &Status{
		VMMetadata:  s.vmMetadata,
		BaseDir:     s.BaseDir,
		GitSSHURLs:  s.gitSSHUrls,
		ServicePort: s.SSHPort,
	}
}

func (s *Server) init() error {
	baseDir := s.BaseDir
	if baseDir == "" {
		var err error
		baseDir, err = os.MkdirTemp("", "git-server")
		if err != nil {
			return err
		}
	}
	// Initialize tempDir if it's not already set (e.g., by a test)
	if s.tempDir == "" {
		s.tempDir = baseDir
	}

	sshDir := filepath.Join(baseDir, "ssh")
	s.authorizedKeysFile = filepath.Join(sshDir, "authorized_keys")
	s.buildDir = filepath.Join(s.BaseDir, "build")
	s.gitDir = filepath.Join(s.BaseDir, "git")
	for _, dir := range []string{sshDir, s.buildDir, s.gitDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// initVM prepares the vmm.VMConfig and cloudinit.UserData for the Git server VM.
func (s *Server) initVM() error {
	// 1. Generate a new SSH key pair to ssh to the vm and push specified repo
	s.clientKeyPath = filepath.Join(s.tempDir, "id_rsa_gitserver")
	clientPublicKeyPath := s.clientKeyPath + ".pub"

	cmd := exec.Command(
		"ssh-keygen",
		"-t",
		"rsa",
		"-b",
		"2048",
		"-f",
		s.clientKeyPath,
		"-N",
		"",
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		return flaterrors.Join(err, fmt.Errorf("output: %s", output), errGenerateSSHKey)
	}
	if err := os.Chmod(s.clientKeyPath, 0o600); err != nil {
		return flaterrors.Join(err, errSetSSHKeyPerms)
	}

	// 2. Configure cloud-init UserData
	clientPublicKey, err := os.ReadFile(clientPublicKeyPath)
	if err != nil {
		return flaterrors.Join(err, errReadSSHPubKey)
	}

	// Create a git user without using cloud-init's authorized_keys
	// (since we have a custom home directory at /srv/git)
	gitUser := cloudinit.NewUserWithAuthorizedKeys(
		"git",
		append(s.AuthorizedKeys, strings.TrimSpace(string(clientPublicKey))),
	)
	gitUser.HomeDir = "/srv/git"

	userData := cloudinit.UserData{
		Hostname:      s.name,
		PackageUpdate: true,
		Packages:      []string{"git", "openssh-server", "qemu-guest-agent"},
		Users:         []cloudinit.User{gitUser},
		WriteFiles:    []cloudinit.WriteFile{},
		RunCommands: []string{
			"sed -i 's/^#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config",
			"sed -i 's/^PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config",
			"sed -i 's/^#PermitRootLogin prohibit-password/PermitRootLogin no/' /etc/ssh/sshd_config",
			"sed -i 's/^PermitRootLogin yes/PermitRootLogin no/' /etc/ssh/sshd_config",
			"systemctl restart sshd",
			"chsh -s /usr/bin/git-shell git",
		},
	}

	// 3. Populate s.vmConfig
	s.vmConfig = vmm.NewVMConfig(s.name, s.imageQCOW2Path, userData)
	// Set temp directory for VM artifacts (disk, ISO files)
	s.vmConfig.TempDir = s.tempDir

	return nil
}

func (s *Server) Teardown() error {
	if s.vmm == nil {
		return nil // Nothing to do if VMM was not initialized
	}

	var errs error
	// Use empty execcontext for teardown
	execCtx := execcontext.New(make(map[string]string), []string{})
	if err := s.vmm.DestroyVM(execCtx, s.vmConfig.Name); err != nil {
		errs = errors.Join(errs, flaterrors.Join(err, errDestroyVM))
	}

	if err := s.vmm.Close(); err != nil {
		errs = errors.Join(errs, flaterrors.Join(err, errCloseVMM))
	}

	if err := os.RemoveAll(s.tempDir); err != nil {
		errs = errors.Join(errs, flaterrors.Join(err, errRemoveTempDir))
	}

	if errs != nil {
		slog.Error(
			"encountered unexpected error while tearing down git server",
			"error",
			errs.Error(),
		)
	}

	return errs
}

func (s *Server) sshClient() (*ssh.Client, error) {
	sshClient, err := ssh.NewClient(
		s.ServerAddr,
		"git",
		s.clientKeyPath,
		fmt.Sprintf("%d", s.SSHPort),
	)
	if err != nil {
		return nil, flaterrors.Join(err, errCreateSSHClient)
	}
	if err := sshClient.AwaitServer(30 * time.Second); err != nil {
		return nil, flaterrors.Join(err, errGitServerNotReady)
	}
	return sshClient, nil
}

func (s *Server) initAndPushRepo(
	execCtx execcontext.Context,
	sshClient *ssh.Client,
	repoName, srcPath string,
) error {
	if stdout, stderr, err := sshClient.Run(
		execCtx,
		"git",
		"init",
		"-b",
		"main",
		"--bare",
		fmt.Sprintf("/srv/git/%s.git", repoName),
	); err != nil {
		return flaterrors.Join(err, fmt.Errorf("stdout=%s; stderr=%s", stdout, stderr), errInitBareRepo)
	}

	// Push from the local source repository to the Git server
	// Create a temporary directory for the local repo working copy
	tempLocalRepoDir, err := os.MkdirTemp("", fmt.Sprintf("gitpush-%s-", repoName))
	if err != nil {
		return flaterrors.Join(err, errCreateTempRepoDir)
	}
	defer os.RemoveAll(tempLocalRepoDir)

	// Copy the source repo to the temp directory
	cpCmd := exec.Command("cp", "-r", srcPath, filepath.Join(tempLocalRepoDir, "repo"))
	if output, err := cpCmd.CombinedOutput(); err != nil {
		return flaterrors.Join(err, fmt.Errorf("output: %s", output), errCopyRepo)
	}

	tempRepoDirPath := filepath.Join(tempLocalRepoDir, "repo")

	// Initialize git if not already initialized (with main as default branch)
	if _, err := os.Stat(filepath.Join(tempRepoDirPath, ".git")); os.IsNotExist(err) {
		initGitCmd := exec.Command("git", "init", "-b", "main")
		initGitCmd.Dir = tempRepoDirPath
		if output, err := initGitCmd.CombinedOutput(); err != nil {
			return flaterrors.Join(err, fmt.Errorf("output: %s", output), errGitInit)
		}

		// Configure git user
		configCmds := [][]string{
			{"git", "config", "user.email", "gitserver@example.com"},
			{"git", "config", "user.name", "Git Server"},
		}
		for _, args := range configCmds {
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Dir = tempRepoDirPath
			if output, err := cmd.CombinedOutput(); err != nil {
				return flaterrors.Join(err, fmt.Errorf("output: %s", output), errGitConfig)
			}
		}

		// Add and commit all files
		addCmd := exec.Command("git", "add", ".")
		addCmd.Dir = tempRepoDirPath
		if output, err := addCmd.CombinedOutput(); err != nil {
			return flaterrors.Join(err, fmt.Errorf("output: %s", output), errGitAdd)
		}

		commitCmd := exec.Command("git", "commit", "-m", "Initial commit")
		commitCmd.Dir = tempRepoDirPath
		if output, err := commitCmd.CombinedOutput(); err != nil {
			return flaterrors.Join(err, fmt.Errorf("output: %s", output), errGitCommit)
		}
	}

	// Add remote and push
	remoteURL := fmt.Sprintf("ssh://git@%s:%d/srv/git/%s.git", s.vmIPAddress, s.SSHPort, repoName)

	// Remove existing origin remote if it exists
	cmd := exec.Command("git", "remote", "remove", "origin")
	cmd.Dir = tempRepoDirPath
	_ = cmd.Run()

	// Add new remote
	cmd = exec.Command("git", "remote", "add", "origin", remoteURL)
	cmd.Dir = tempRepoDirPath
	if output, err := cmd.CombinedOutput(); err != nil {
		return flaterrors.Join(err, fmt.Errorf("output: %s", output), errAddGitRemote)
	}

	// Commit any uncommitted changes
	cmd = exec.Command("git", "add", ".")
	cmd.Dir = tempRepoDirPath
	_ = cmd.Run()

	cmd = exec.Command("git", "commit", "-m", "Sync from source", "--allow-empty")
	cmd.Dir = tempRepoDirPath
	_ = cmd.Run()

	// Push to the server
	cmd = exec.Command("git", "push", "-u", "origin", "HEAD")
	cmd.Dir = tempRepoDirPath
	cmd.Env = append(
		os.Environ(),
		fmt.Sprintf(
			"GIT_SSH_COMMAND=ssh -i %s -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null",
			s.clientKeyPath,
		),
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		return flaterrors.Join(err, fmt.Errorf("output: %s", output), errPushRepo)
	}

	return nil
}

func (s *Server) GetRepoUrl(repoName string) string {
	return fmt.Sprintf("ssh://git@%s/srv/git/%s.git", s.ServerAddr, repoName)
}

func (s *Server) GetVMIPAddress() string {
	return s.vmIPAddress
}
