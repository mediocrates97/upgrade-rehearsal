// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build integration

package step

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target/compose"
)

func TestPostgresSeedAndAssert(t *testing.T) {
	dir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	instance, err := compose.New(execx.Real{}, compose.Config{ManifestDir: dir, File: "postgres-compose.yaml", VersionEnv: "APP_VERSION", PathID: t.Name(), InstallTimeout: 3 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
	})
	if err := instance.Install(t.Context(), "1"); err != nil {
		t.Fatal(err)
	}
	env := Env{Target: instance, ManifestDir: dir}
	seed := sqlStep(t, manifest.SQL{Service: "db", User: "postgres", Database: "postgres", File: "seed.sql"})
	if got := seed.Run(t.Context(), env); got.Status != Passed {
		t.Fatalf("seed = %+v", got)
	}
	check := sqlStep(t, manifest.SQL{Service: "db", User: "postgres", Database: "postgres", Query: "select count(*) from items", Expect: "3"})
	if got := check.Run(t.Context(), env); got.Status != Passed {
		t.Errorf("assert row count = %+v", got)
	}
}

func TestMariaDBSeedAndAssert(t *testing.T) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	password := hex.EncodeToString(random[:])
	t.Setenv("REHEARSE_TEST_MARIADB_PASSWORD", password)
	dir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	instance, err := compose.New(execx.Real{}, compose.Config{ManifestDir: dir, File: "mariadb-compose.yaml", VersionEnv: "APP_VERSION", PathID: t.Name(), InstallTimeout: 3 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
	})
	if err := instance.Install(t.Context(), "1"); err != nil {
		t.Fatal(err)
	}
	env := Env{Target: instance, ManifestDir: dir}
	spec := manifest.SQL{Engine: "mariadb", Service: "db", User: "app", Database: "appdb", Env: map[string]string{"MYSQL_PWD": password}}
	spec.File = "seed.sql"
	if got := sqlStep(t, spec).Run(t.Context(), env); got.Status != Passed {
		t.Fatalf("seed = %+v", got)
	}
	spec.File, spec.Query, spec.Expect = "", "select count(*) from items", "3"
	if got := sqlStep(t, spec).Run(t.Context(), env); got.Status != Passed {
		t.Errorf("assert row count = %+v", got)
	}
	spec.Env = nil
	if got := sqlStep(t, spec).Run(t.Context(), env); got.Status != Failed {
		t.Errorf("query without the password should fail, got %+v", got)
	}
}
