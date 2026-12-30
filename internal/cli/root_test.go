package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelpDoesNotRequireCredentials(t *testing.T) {
	t.Setenv("MONZO_CLIENT_ID", "")
	t.Setenv("MONZO_CLIENT_SECRET", "")

	root := NewRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("help: %v", err)
	}
	got := out.String()
	for _, want := range []string{"login", "whoami", "balance", "transactions", "--json"} {
		if !strings.Contains(got, want) {
			t.Fatalf("help output missing %q:\n%s", want, got)
		}
	}
}

func TestUnknownFlagIsRejected(t *testing.T) {
	root := NewRoot()
	root.SetArgs([]string{"balance", "--nope"})
	if err := root.Execute(); err == nil {
		t.Fatal("expected unknown flag error")
	}
}
