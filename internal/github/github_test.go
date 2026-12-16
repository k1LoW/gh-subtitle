package github

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    *ParsedURL
		wantErr bool
	}{
		{
			name: "PR URL",
			url:  "https://github.com/owner/repo/pull/123",
			want: &ParsedURL{Owner: "owner", Repo: "repo", Type: "pull", Number: 123},
		},
		{
			name: "Issue URL",
			url:  "https://github.com/owner/repo/issues/456",
			want: &ParsedURL{Owner: "owner", Repo: "repo", Type: "issues", Number: 456},
		},
		{
			name: "Discussion URL",
			url:  "https://github.com/owner/repo/discussions/789",
			want: &ParsedURL{Owner: "owner", Repo: "repo", Type: "discussions", Number: 789},
		},
		{
			name:    "invalid URL - too short",
			url:     "https://github.com/owner/repo",
			wantErr: true,
		},
		{
			name:    "invalid URL - bad number",
			url:     "https://github.com/owner/repo/pull/abc",
			wantErr: true,
		},
		{
			name:    "unsupported type",
			url:     "https://github.com/owner/repo/wiki/123",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.want != nil {
				if got.Owner != tt.want.Owner || got.Repo != tt.want.Repo || got.Type != tt.want.Type || got.Number != tt.want.Number {
					t.Errorf("ParseURL() = %+v, want %+v", got, tt.want)
				}
			}
		})
	}
}

func fakeGh(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil { //nolint:gosec
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestGhCommandIgnoresStderrOnSuccess(t *testing.T) {
	fakeGh(t, "echo 'hint: something' >&2\necho '{\"a\":1}'\n")
	out, err := ghCommand("pr", "view")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != `{"a":1}` {
		t.Errorf("got %q", got)
	}
}

func TestGhCommandErrorIncludesStderr(t *testing.T) {
	fakeGh(t, "echo 'boom' >&2\nexit 1\n")
	_, err := ghCommand("pr", "view")
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGhAPIUpdateField(t *testing.T) {
	t.Run("success with stderr hint", func(t *testing.T) {
		fakeGh(t, "echo 'hint' >&2\necho '{}'\n")
		if err := ghAPIUpdateField("PATCH", "repos/o/r/issues/1", "body", "x"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("422 on stderr", func(t *testing.T) {
		fakeGh(t, "echo 'gh: Validation Failed (HTTP 422)' >&2\nexit 1\n")
		err := ghAPIUpdateField("PATCH", "repos/o/r/issues/1", "body", "x")
		if !errors.Is(err, ErrValidationFailed) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("422 on stdout", func(t *testing.T) {
		fakeGh(t, "echo '{\"message\":\"Validation Failed\"}'\nexit 1\n")
		err := ghAPIUpdateField("PATCH", "repos/o/r/issues/1", "body", "x")
		if !errors.Is(err, ErrValidationFailed) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("other failure", func(t *testing.T) {
		fakeGh(t, "echo 'nope' >&2\nexit 1\n")
		err := ghAPIUpdateField("PATCH", "repos/o/r/issues/1", "body", "x")
		if err == nil || errors.Is(err, ErrValidationFailed) || !strings.Contains(err.Error(), "nope") {
			t.Errorf("got %v", err)
		}
	})
}
