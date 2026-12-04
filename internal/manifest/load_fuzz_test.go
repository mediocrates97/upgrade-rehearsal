// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzLoadMalformedYAML(f *testing.F) {
	f.Add([]byte("apiVersion: rehearsal/v1alpha1\nkind: Rehearsal\n"))
	f.Add([]byte("versions: [unterminated"))
	f.Add([]byte("target:\n  compose:\n    file: [1, 2\n"))
	f.Add([]byte{0, 0xff, '{', '}'})
	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(t.TempDir(), "rehearsal.yaml")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		m, err := Load(path)
		if err == nil {
			_ = m.Validate()
		}
	})
}
