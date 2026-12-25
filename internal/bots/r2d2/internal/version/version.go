package version

import mfversion "github.com/ryangerardwilson/millennium-falcon/internal/version"

var (
	Version    = mfversion.Version
	Commit     = "unknown"
	SourceHash = "unknown"
	BuildTime  = "unknown"
)

// String is the semantic version alone.
func String() string {
	return Version
}
