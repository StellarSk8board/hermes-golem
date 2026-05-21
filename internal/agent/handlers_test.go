package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRunPowerShell(t *testing.T) {
	a := &Agent{}
	ctx := context.Background()

	tests := []struct {
		name    string
		command string
		wantErr bool
	}{
		{"echo", `Write-Output "hello"`, false},
		{"exit 0", `exit 0`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut string
			err := a.runPowerShell(ctx, tt.command, &out, &errOut)
			if (err != nil) != tt.wantErr {
				t.Errorf("runPowerShell() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestWriteFile(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "test.txt")
	data := []byte("hello world")

	err := writeFile(path, data)
	if err != nil {
		t.Fatalf("writeFile() = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back = %v", err)
	}
	if string(got) != "hello world" {
		t.Errorf("got %q, want %q", got, "hello world")
	}
}

func TestReadFile(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "readtest.txt")
	want := []byte("line1\nline2\n")
	if err := os.WriteFile(path, want, 0644); err != nil {
		t.Fatalf("setup = %v", err)
	}

	got, err := readFile(path)
	if err != nil {
		t.Fatalf("readFile() = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHandleFileCopy_Put(t *testing.T) {
	// handleFileCopy requires a live WebSocket connection (sendJSON).
	// Test the underlying file operations directly instead.
	tmp := t.TempDir()
	path := filepath.Join(tmp, "put_test.bin")
	data := []byte("binary content")

	// writeFile is the core operation tested here
	err := writeFile(path, data)
	if err != nil {
		t.Fatalf("writeFile() = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back = %v", err)
	}
	if string(got) != "binary content" {
		t.Errorf("got %q, want %q", got, "binary content")
	}
}

func TestGenerateShortID(t *testing.T) {
	id1 := generateShortID()
	id2 := generateShortID()
	if id1 == id2 {
		t.Errorf("two calls returned same id: %q", id1)
	}
	if len(id1) != 8 {
		t.Errorf("expected 8 chars, got %d", len(id1))
	}
}

func TestGetHostname(t *testing.T) {
	name := getHostname()
	if name == "" || name == "windows-unknown" {
		t.Errorf("getHostname() = %q, want non-empty", name)
	}
}

func TestGetOSVersion(t *testing.T) {
	v := getOSVersion()
	if v == "" {
		t.Errorf("getOSVersion() returned empty")
	}
}