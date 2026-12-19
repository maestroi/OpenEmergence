// Package openemergence is the module root. It carries only the embedded
// VERSION manifest so `openemergence --version` prints the manifest's content
// from any build (PLAN Rulings: VERSION is the single source for --version,
// the release workflow's tag check and the CHANGELOG section). //go:embed
// cannot reference files above a package directory, so this one root file
// holds the manifest and cmd/openemergence imports it.
package openemergence

import _ "embed"

// Version is the root VERSION file's content, embedded at build time.
//
//go:embed VERSION
var Version string
