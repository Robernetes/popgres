package migrations

import (
	"github.com/Robernetes/popgres/core"
)

// popgres v1.2 RLS changes.
//
// Regenerates the policies of the rules with time macros (@now, @todayStart, etc.),
// because their values were fixed when the policies were created. The other
// policies are not changed (and nothing is done if RLS is not installed).
func init() {
	core.SystemMigrations.Register(func(txApp core.App) error {
		return core.SyncRLSPolicies(txApp)
	}, nil)
}
