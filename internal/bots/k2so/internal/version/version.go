package version

import mfversion "github.com/ryangerardwilson/millennium-falcon/internal/version"

// Version is inherited from the unified mf release version.
var (
	Version    = mfversion.Version
	Commit     = ""
	SourceHash = ""
	BuildTime  = ""
)

// String is the semantic version alone.
func String() string {
	return Version
}
