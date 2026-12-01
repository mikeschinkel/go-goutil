package goutil_test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-goutil"
)

func TestParseModulePath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "publishable path", path: "github.com/mikeschinkel/go-goutil"},
		{name: "v2 suffix", path: "github.com/mikeschinkel/go-goutil/v2"},
		{name: "first element without a dot", path: "goutil/pkg", wantErr: true},
		{name: "v1 suffix", path: "github.com/mikeschinkel/go-goutil/v1", wantErr: true},
		{name: "v0 suffix", path: "github.com/mikeschinkel/go-goutil/v0", wantErr: true},
		{name: "empty", path: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := goutil.ParseModulePath(tt.path)
			if tt.wantErr {
				if !errors.Is(err, goutil.ErrInvalidModulePath) {
					t.Fatalf("ParseModulePath(%q) error = %v, want ErrInvalidModulePath", tt.path, err)
				}
				if got != "" {
					t.Errorf("ParseModulePath(%q) = %q on error, want empty", tt.path, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseModulePath(%q) error = %v", tt.path, err)
			}
			if got != goutil.ModulePath(tt.path) {
				t.Errorf("ParseModulePath(%q) = %q", tt.path, got)
			}
		})
	}
}
