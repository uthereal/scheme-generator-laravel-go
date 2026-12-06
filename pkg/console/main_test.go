package console_test

import (
	"flag"
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com"
)

// flagRegistrar is implemented by Laravel console commands that register flags.
type flagRegistrar interface {
	// Flags registers command-line flags onto flags.
	Flags(flags *flag.FlagSet)
}

// flagDefaults collects every registered flag's default value for cmd.
func flagDefaults(t *testing.T, cmd laravel.Command) map[string]string {
	t.Helper()

	fs := flag.NewFlagSet(cmd.Name(), flag.ContinueOnError)
	flagged, ok := cmd.(flagRegistrar)
	require.True(t, ok)
	flagged.Flags(fs)

	mapFlagToDefault := make(map[string]string)
	fs.VisitAll(func(f *flag.Flag) {
		mapFlagToDefault[f.Name] = f.DefValue
	})
	return mapFlagToDefault
}
