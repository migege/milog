package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"golang.org/x/crypto/bcrypt"
)

func TestAdd(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    int
		b    int
		want string
	}{
		{name: "positive", a: 2, b: 3, want: "5"},
		{name: "negative", a: -4, b: 1, want: "-3"},
		{name: "zero", want: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Add(tt.a, tt.b); got != tt.want {
				t.Fatalf("Add(%d, %d) = %q, want %q", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestConfigureSecurity(t *testing.T) {
	previousMode := web.BConfig.RunMode
	previousKey := web.BConfig.WebConfig.XSRFKey
	previousEnabled := web.BConfig.WebConfig.EnableXSRF
	previousEnvironment, hadEnvironment := os.LookupEnv("MILOG_XSRF_KEY")
	t.Cleanup(func() {
		web.BConfig.RunMode = previousMode
		web.BConfig.WebConfig.XSRFKey = previousKey
		web.BConfig.WebConfig.EnableXSRF = previousEnabled
		if hadEnvironment {
			_ = os.Setenv("MILOG_XSRF_KEY", previousEnvironment)
		} else {
			_ = os.Unsetenv("MILOG_XSRF_KEY")
		}
	})

	web.BConfig.RunMode = "prod"
	web.BConfig.WebConfig.EnableXSRF = false
	if err := os.Setenv("MILOG_XSRF_KEY", strings.Repeat("x", 32)); err != nil {
		t.Fatal(err)
	}
	configureSecurity()
	if !web.BConfig.WebConfig.EnableXSRF || web.BConfig.WebConfig.XSRFKey != strings.Repeat("x", 32) {
		t.Fatal("production security was not enabled")
	}

	if err := os.Setenv("MILOG_XSRF_KEY", "short"); err != nil {
		t.Fatal(err)
	}
	assertPanics(t, configureSecurity)
	if err := os.Unsetenv("MILOG_XSRF_KEY"); err != nil {
		t.Fatal(err)
	}
	assertPanics(t, configureSecurity)
}

func assertPanics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestHashPassword(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	if err := hashPassword(strings.NewReader("correct horse battery staple\n"), &output); err != nil {
		t.Fatal(err)
	}
	hash := strings.TrimSpace(output.String())
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("correct horse battery staple")); err != nil {
		t.Fatalf("generated hash does not match: %v", err)
	}

	if err := hashPassword(strings.NewReader("short\n"), &bytes.Buffer{}); err == nil {
		t.Fatal("short password was accepted")
	}
	readErr := errors.New("read failed")
	if err := hashPassword(errorReader{err: readErr}, &bytes.Buffer{}); !errors.Is(err, readErr) {
		t.Fatalf("read error = %v", err)
	}
	writeErr := errors.New("write failed")
	if err := hashPassword(strings.NewReader("correct horse battery staple\n"), errorWriter{err: writeErr}); !errors.Is(err, writeErr) {
		t.Fatalf("write error = %v", err)
	}
}

type errorReader struct{ err error }

func (e errorReader) Read([]byte) (int, error) { return 0, e.err }

type errorWriter struct{ err error }

func (e errorWriter) Write([]byte) (int, error) { return 0, e.err }
