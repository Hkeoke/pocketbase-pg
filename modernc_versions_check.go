package pocketbase

import (
	"github.com/pocketbase/pocketbase/core"
)

const (
	// ModerncDepsCheckHookId is kept for backwards compatibility but is a no-op for PostgreSQL.
	ModerncDepsCheckHookId = "pbModerncDepsCheck"
)

// checkModerncDeps is a no-op for PostgreSQL builds.
// The original function checked modernc.org/sqlite driver version compatibility,
// which is not relevant when using PostgreSQL.
func checkModerncDeps(app core.App) {
	// No-op: PostgreSQL driver does not need modernc version checking.
}
