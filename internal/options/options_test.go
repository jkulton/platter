package options

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateAuth(t *testing.T) {
	for auth, wantErr := range map[string]bool{
		"":           false,
		"user:pass":  false,
		"user:pa:ss": false, // colons are allowed in the password
		"user:pass:": false,
		"user":       true,
		"user:":      true,
		":pass":      true,
		":":          true,
		"user::":     false, // password is ":"
	} {
		t.Run(auth, func(t *testing.T) {
			if err := validateAuth(auth); (err != nil) != wantErr {
				t.Errorf("validateAuth(%q) error = %v, want error %t", auth, err, wantErr)
			}
		})
	}
}

func TestValidateDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	for name, tt := range map[string]struct {
		path    string
		wantErr bool
	}{
		"existing directory": {dir, false},
		"missing directory":  {filepath.Join(dir, "nope"), true},
		"regular file":       {file, true},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateDirectory(tt.path); (err != nil) != tt.wantErr {
				t.Errorf("validateDirectory(%q) error = %v, want error %t", tt.path, err, tt.wantErr)
			}
		})
	}
}
