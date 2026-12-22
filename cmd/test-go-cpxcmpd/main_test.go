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

func TestCpxCmpd(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "test-go-cpxcmpd")
	stdout := new(bytes.Buffer)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", executable, ".")
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("build failed: %v\n%s\n", err, stdout.String())
	}

	cmd = exec.Command(executable)
	cmd.Dir = t.TempDir()
	stdout.Reset()
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("error: %v\n%s\n", err, string(stdout.Bytes()))
	}
}
