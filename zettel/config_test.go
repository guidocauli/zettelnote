package zettel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigPositionalArg(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadConfig([]string{dir})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absDir, _ := filepath.Abs(dir)
	if cfg.NotesDir != absDir {
		t.Errorf("expected %s, got %s", absDir, cfg.NotesDir)
	}
}

func TestLoadConfigDirFlag(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadConfig([]string{"-dir", dir})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absDir, _ := filepath.Abs(dir)
	if cfg.NotesDir != absDir {
		t.Errorf("expected %s, got %s", absDir, cfg.NotesDir)
	}
}

func TestLoadConfigDirFlagOverridesPositional(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	cfg, err := LoadConfig([]string{"-dir", dir1, dir2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absDir1, _ := filepath.Abs(dir1)
	if cfg.NotesDir != absDir1 {
		t.Errorf("expected %s (from -dir), got %s", absDir1, cfg.NotesDir)
	}
}

func TestLoadConfigEnvVar(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("ZETTEL_NOTES_DIR", dir)
	defer os.Unsetenv("ZETTEL_NOTES_DIR")

	cfg, err := LoadConfig([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absDir, _ := filepath.Abs(dir)
	if cfg.NotesDir != absDir {
		t.Errorf("expected %s, got %s", absDir, cfg.NotesDir)
	}
}

func TestLoadConfigFlagOverridesEnv(t *testing.T) {
	envDir := t.TempDir()
	flagDir := t.TempDir()
	os.Setenv("ZETTEL_NOTES_DIR", envDir)
	defer os.Unsetenv("ZETTEL_NOTES_DIR")

	cfg, err := LoadConfig([]string{"-dir", flagDir})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	absDir, _ := filepath.Abs(flagDir)
	if cfg.NotesDir != absDir {
		t.Errorf("expected %s (from flag), got %s", absDir, cfg.NotesDir)
	}
}

func TestLoadConfigNonexistentDir(t *testing.T) {
	_, err := LoadConfig([]string{"/nonexistent/path/zettel-test-12345"})
	if err == nil {
		t.Fatal("expected error for nonexistent dir")
	}
}

func TestLoadConfigFileNotDir(t *testing.T) {
	f := filepath.Join(t.TempDir(), "afile.txt")
	os.WriteFile(f, []byte("x"), 0644)

	_, err := LoadConfig([]string{f})
	if err == nil {
		t.Fatal("expected error for file instead of dir")
	}
}

func TestLoadConfigTildeExpansion(t *testing.T) {
	home, _ := os.UserHomeDir()
	_, err := LoadConfig([]string{"~/notes-nonexistent-zettel"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !containsStr(err.Error(), home) {
		t.Errorf("expected expanded path with %s in error, got: %s", home, err.Error())
	}
}

func TestReadConfigFileBasic(t *testing.T) {
	home := t.TempDir()
	os.Setenv("HOME", home)
	defer os.Unsetenv("HOME")

	configDir := filepath.Join(home, ".config", "zettel")
	os.MkdirAll(configDir, 0755)

	notesDir := filepath.Join(home, "mynotes")
	os.MkdirAll(notesDir, 0755)

	configContent := "# Zettelkasten config\nnotes_dir: " + notesDir + "\n"
	os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(configContent), 0644)

	result := readConfigFile()
	if result != notesDir {
		t.Errorf("expected %s, got %s", notesDir, result)
	}
}

func TestReadConfigFileQuoted(t *testing.T) {
	home := t.TempDir()
	os.Setenv("HOME", home)
	defer os.Unsetenv("HOME")

	configDir := filepath.Join(home, ".config", "zettel")
	os.MkdirAll(configDir, 0755)

	notesDir := filepath.Join(home, "quoted-notes")
	os.MkdirAll(notesDir, 0755)

	configContent := "notes_dir: \"" + notesDir + "\"\n"
	os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(configContent), 0644)

	result := readConfigFile()
	if result != notesDir {
		t.Errorf("expected %s, got %s", notesDir, result)
	}
}

func TestReadConfigFileMissing(t *testing.T) {
	home := t.TempDir()
	os.Setenv("HOME", home)
	defer os.Unsetenv("HOME")

	result := readConfigFile()
	if result != "" {
		t.Errorf("expected empty string, got %s", result)
	}
}

func TestExpandTildeFunc(t *testing.T) {
	fakeHome := "/home/testuser"
	os.Setenv("HOME", fakeHome)
	defer os.Unsetenv("HOME")

	tests := []struct{ in, want string }{
		{"~", fakeHome},
		{"~/foo", filepath.Join(fakeHome, "foo")},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
	}
	for _, tt := range tests {
		got := expandTilde(tt.in)
		if got != tt.want {
			t.Errorf("expandTilde(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}