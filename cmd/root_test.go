package cmd

import "testing"

func TestGetAgentCommandRegistration(t *testing.T) {
	command, _, err := rootCmd.Find([]string{"getAgent"})
	if err != nil {
		t.Fatal(err)
	}
	if command != getAgentCmd {
		t.Fatalf("resolved to %q", command.Name())
	}
	if command.InheritedFlags().Lookup("config") == nil {
		t.Fatal("missing inherited --config flag")
	}
}
