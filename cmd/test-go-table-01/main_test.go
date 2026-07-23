// Copyright ©2017 The Gonum Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main_test

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTableRWCmd(t *testing.T) {
	tempDir := t.TempDir()
	writer := filepath.Join(tempDir, "test-go-table-01")
	reader := filepath.Join(tempDir, "test-go-table-01-readback")

	buildCommand(t, writer, ".")
	buildCommand(t, reader, "../test-go-table-01-readback")
	runCommand(t, tempDir, writer)
	runCommand(t, tempDir, reader)
}

func buildCommand(t *testing.T, output, pkg string) {
	t.Helper()
	stdout := new(bytes.Buffer)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", output, pkg)
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("build failed: %v\n%s\n", err, stdout.String())
	}
}

func runCommand(t *testing.T, dir, executable string) {
	t.Helper()
	stdout := new(bytes.Buffer)
	cmd := exec.Command(executable)
	cmd.Dir = dir
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("command failed: %v\n%s\n", err, stdout.String())
	}
}
