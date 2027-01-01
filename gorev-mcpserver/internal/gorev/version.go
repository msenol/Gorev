package gorev

// buildVersion is the version of the build: the binary sets it at start-up
// (cmd/gorev knows the version the build was given), and the records the
// server writes name it, as an export does. Empty in a process which was
// never a binary of Gorev, as in a test which does not set it.
var buildVersion string

// SetBuildVersion records the version of the build in this process
func SetBuildVersion(version string) {
	buildVersion = version
}

// BuildVersion answers the version of the build, or "unknown" when the
// process never set one
func BuildVersion() string {
	if buildVersion == "" {
		return "unknown"
	}
	return buildVersion
}
