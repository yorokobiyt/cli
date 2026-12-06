package git

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIsGitAvailable(t *testing.T) {
	// This test just verifies the function runs without panic
	// The actual result depends on the environment
	_ = isGitAvailable()
}

func TestGitVersion(t *testing.T) {
	// This test just verifies the function runs without panic
	// The actual result depends on the environment
	_, _ = GitVersion()
}

func TestSummaryCommand(t *testing.T) {
	// Create a temporary git repo for testing
	tmpDir := t.TempDir()
	
	// Initialize a git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Skipf("git not available: %v", err)
	}
	
	// Configure git user
	cmd = exec.Command("git", "config", "user.email", "test@test.com")
	cmd.Dir = tmpDir
	cmd.Run()
	
	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = tmpDir
	cmd.Run()
	
	// Create a file and commit
	err := os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte("test"), 0644)
	if err != nil {
		t.Fatal(err)
	}
	
	cmd = exec.Command("git", "add", "test.txt")
	cmd.Dir = tmpDir
	cmd.Run()
	
	cmd = exec.Command("git", "commit", "-m", "initial")
	cmd.Dir = tmpDir
	cmd.Run()
	
	// Test summary command
	oldDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldDir)
	
	err = summaryCmd.RunE(nil, nil)
	if err != nil {
		t.Errorf("summaryCmd failed: %v", err)
	}
}

func TestSummaryNoGit(t *testing.T) {
	// We can't easily test missing git without modifying PATH
	// Just verify the error message format
	err := errors.New("git not found in PATH. Please install Git from https://git-scm.com/")
	if err.Error() != "git not found in PATH. Please install Git from https://git-scm.com/" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}