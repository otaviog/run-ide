// Package version is the single source of truth for the run-ide version.
//
// The release workflow reads Version to tag and cut a GitHub release, and the
// CI workflow fails a pull request that does not change it. Bump it in any PR
// that changes behavior; the release workflow refuses to cut a release when the
// version did not change.
package version

// Version is the current release version, without a leading "v". The release
// workflow derives the git tag by prefixing it with "v" (e.g. "v" + Version).
const Version = "0.2.0"
