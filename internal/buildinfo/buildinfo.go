// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package buildinfo reports the version and provenance of the binary.
package buildinfo

import (
	"runtime"
	"runtime/debug"
)

// These values can be set with -ldflags -X during a release build.
var (
	Version string
	Commit  string
	Date    string
)

// Info contains the version and provenance shown by the CLI.
type Info struct {
	Version   string
	Commit    string
	Date      string
	GoVersion string
}

// Current returns linker values, then build metadata, then useful defaults.
func Current() Info {
	info := Info{Version: Version, Commit: Commit, Date: Date, GoVersion: runtime.Version()}
	if build, ok := debug.ReadBuildInfo(); ok {
		if build.GoVersion != "" {
			info.GoVersion = build.GoVersion
		}
		if info.Version == "" && build.Main.Version != "(devel)" {
			info.Version = build.Main.Version
		}
		for _, setting := range build.Settings {
			switch setting.Key {
			case "vcs.revision":
				if info.Commit == "" {
					info.Commit = setting.Value
				}
			case "vcs.time":
				if info.Date == "" {
					info.Date = setting.Value
				}
			}
		}
	}
	if info.Version == "" {
		info.Version = "dev"
	}
	if info.Commit == "" {
		info.Commit = "unknown"
	}
	if info.Date == "" {
		info.Date = "unknown"
	}
	return info
}
