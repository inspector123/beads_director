package main

import (
	"context"
	"testing"
)

// TestGitBackupIsNoOp verifies that gitBackup is a no-op and returns nil.
func TestGitBackupIsNoOp(t *testing.T) {
	err := gitBackup(context.Background())
	if err != nil {
		t.Fatalf("gitBackup should be a no-op, got error: %v", err)
	}
}
