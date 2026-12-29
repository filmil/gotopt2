package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	t.Setenv("GOTOPT2_VALIDATE_TEST_INT", "not-an-int")
	for _, tc := range []struct {
		name   string
		config string
		args   []string
		want   string
	}{
		{"valid", "flags:\n- name: count\n  type: int\n  default: 3\n  required: true\n  env: GOTOPT2_VALIDATE_TEST_INT\n- name: enabled\n  type: bool\n  default: true\n- name: label\n  type: string\n- name: items\n  type: stringlist\n", []string{"validate"}, ""},
		{"no flags", "flags: []\n", []string{"validate"}, ""},
		{"invalid YAML", "flags: [", []string{"validate"}, "decoding configuration"},
		{"invalid int default", "flags:\n- name: count\n  type: int\n  default: nope\n", []string{"validate"}, "invalid syntax"},
		{"invalid bool default", "flags:\n- name: enabled\n  type: bool\n  default: nope\n", []string{"validate"}, "not a bool"},
		{"unknown type", "flags:\n- name: value\n  type: unknown\n", []string{"validate"}, "unknown type"},
		{"duplicate name", "flags:\n- name: value\n  type: string\n- name: value\n  type: bool\n", []string{"validate"}, "duplicate flag name"},
		{"leading dash", "flags:\n- name: -bad\n  type: string\n", []string{"validate"}, "invalid flag name"},
		{"equals sign", "flags:\n- name: bad=name\n  type: string\n", []string{"validate"}, "invalid flag name"},
		{"missing name", "flags:\n- type: string\n", []string{"validate"}, "invalid flag name"},
		{"unexpected arguments", "flags: []\n", []string{"validate", "--unknown"}, "usage: gotopt2 validate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			err := run(strings.NewReader(tc.config), tc.args, &output)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("run() error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("run() error = %v, want containing %q", err, tc.want)
			}
			if output.Len() != 0 {
				t.Fatalf("validation generated shell output: %q", output.String())
			}
		})
	}
}

func TestValidateCommandPreservesArgumentParsing(t *testing.T) {
	var output bytes.Buffer
	err := run(strings.NewReader("flags:\n- name: label\n  type: string\n"),
		[]string{"--label", "chosen", "--", "validate"}, &output)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"gotopt2_label='chosen'", "('validate')"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output %q does not contain %q", output.String(), want)
		}
	}
}

func TestHelpExitCode(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		// Mock the stdin so it reads a config
		r, w, _ := os.Pipe()
		w.WriteString("flags:\n- name: foo\n  type: string\n")
		w.Close()
		os.Stdin = r

		os.Args = []string{"gotopt2", "--help"}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestHelpExitCode")
	cmd.Env = append(os.Environ(), "BE_CRASHER=1")
	err := cmd.Run()
	if e, ok := err.(*exec.ExitError); ok && !e.Success() {
		if e.ExitCode() != 11 {
			t.Fatalf("expected exit code 11, got %d", e.ExitCode())
		}
		return
	}
	t.Fatalf("process ran with err %v, want exit status 11", err)
}
