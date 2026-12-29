package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Reuse the test executable as both the launcher and a fake Spotify helper.
func TestMain(m *testing.M) {
	if os.Getenv("SPCLI_TEST_CHILD") == "1" {
		if strings.HasPrefix(filepath.Base(os.Args[0]), "fake helper") {
			for _, arg := range os.Args[1:] {
				os.Stdout.WriteString(arg + "\x00")
			}
			io.Copy(os.Stdout, os.Stdin)
			os.Stderr.WriteString("diagnostic")
			os.Exit(37)
		}
		main()
		return
	}
	os.Exit(m.Run())
}

func TestForward(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	helper := filepath.Join(dir, "fake helper.exe")
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, data, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SPCLI_TEST_CHILD", "1")
	t.Setenv(override, helper)
	args := []string{"--help", "", "周杰伦 test", "a\"b", "&&", "a b\\"}
	cmd := exec.Command(self, args...)
	var out, diag bytes.Buffer
	cmd.Stdin = strings.NewReader("input")
	cmd.Stdout, cmd.Stderr = &out, &diag
	err = cmd.Run()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 37 || out.String() != strings.Join(args, "\x00")+"\x00input" || diag.String() != "diagnostic" {
		t.Fatalf("run: %v, stdout %q, stderr %q", err, out.String(), diag.String())
	}
}

func TestInvalidOverride(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, path := range []string{self, dir, filepath.Join(dir, "missing"), "relative"} {
		t.Setenv(override, path)
		if _, err := locate(); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}
