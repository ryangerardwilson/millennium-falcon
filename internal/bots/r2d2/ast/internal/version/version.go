package version

import mfversion "github.com/ryangerardwilson/millennium-falcon/internal/version"

// Version is the semantic version, inherited from the unified mf version.
var Version = mfversion.Version

// Commit is the short git SHA when available (ldflags).
var Commit = ""

// SourceHash is a hash of the Go sources used to build this binary.
var SourceHash = ""

// BuildTime is RFC3339 UTC build time when stamped (ldflags).
var BuildTime = ""

// Dirty reports whether the stamped commit was qualified as dirty.
func Dirty() bool {
	return len(Commit) > 6 && Commit[len(Commit)-6:] == "-dirty"
}

// String returns the semantic version alone.
func String() string {
	return Version
}
