package version

// Version is the k2so release. install.sh stamps the commit beside it, not
// into it.
var (
	Version    = "2.5.1"
	Commit     = ""
	SourceHash = ""
	BuildTime  = ""
)

// String is the version printed by the k2so binary: the semantic version
// alone. The commit stamped into Commit is not part of it.
func String() string {
	return Version
}
