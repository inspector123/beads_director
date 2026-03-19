package main

import (
	"context"
)

// gitBackup is a no-op. Previously committed backup JSONL files into the
// project's git repo, which caused 179MB+ files to pollute git history when
// rig worktrees (polecats) shared a Dolt DB with 66K+ issues. The daemon's
// jsonl_git_backup patrol handles git-based JSONL backup to a dedicated
// archive repo instead.
func gitBackup(_ context.Context) error {
	return nil
}
