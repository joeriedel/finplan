// Copyright (c) 2026 Joseph Riedel
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/joeriedel/finplan/internal/store"
)

var (
	seedOnce sync.Once
	seedDir  string
	seedFile string
	seedErr  error
)

// TestMain removes the shared seeded database, if a test made it.
func TestMain(m *testing.M) {
	code := m.Run()
	if seedDir != "" {
		os.RemoveAll(seedDir)
	}
	os.Exit(code)
}

// seededCopy returns the path of a private copy of the demo database, seeded once per test run. The seed is closed before it is copied, so the copy is one complete file.
func seededCopy(t *testing.T) string {
	t.Helper()
	seedOnce.Do(func() {
		// Not demoPrefix: openDemo sweeps those folders.
		if seedDir, seedErr = os.MkdirTemp("", "finplan-test-seed-"); seedErr != nil {
			return
		}
		seedFile = filepath.Join(seedDir, "seed.db")
		var st *store.Store
		if st, seedErr = seedDemo(seedFile); seedErr == nil {
			seedErr = st.Close()
		}
	})
	if seedErr != nil {
		t.Fatal(fmt.Errorf("seed the shared demo database: %w", seedErr))
	}
	data, err := os.ReadFile(seedFile)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "seed.db")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// seededStore opens a private copy of the demo database, closed when the test ends.
func seededStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(seededCopy(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}
