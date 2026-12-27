package opts

import (
	"flag"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGotopt2(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		input     string
		expected  string
		wantError error
	}{
		{
			name: "Basic",
			args: []string{"-foo=bar", "arg"},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: string
- name: "baz"
  help: "This is baz"
  type: string
  default: "value"
`,
			expected: `# gotopt2:generated:begin
gotopt2_baz='value'
gotopt2_foo='bar'
gotopt2_args__=('arg')
# gotopt2:generated:end
`,
		},
		{
			name: "Help",
			args: []string{"--help"},
			input: `
flags:
- name: "foo"
  type: string
`,
			wantError: flag.ErrHelp,
		},
		{
			name: "String list",
			args: []string{"-foo=bar,baz,bat", "arg"},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: stringlist
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo__list=('bar' 'baz' 'bat')
gotopt2_args__=('arg')
# gotopt2:generated:end
`,
		},
		{
			// Note, an empty list is indistinguishable from an undefined variable.
			name: "Empty string list",
			args: []string{"-foo="},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: stringlist
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo__list=()
# gotopt2:generated:end
`,
		},
		{
			name: "Basic with declaration",
			args: []string{"-foo=bar", "arg"},
			input: `
declaration: "some_declaration"
flags:
- name: "foo"
  help: "This is foo"
  type: string
`,
			expected: `# gotopt2:generated:begin
some_declaration gotopt2_foo='bar'
some_declaration gotopt2_args__=('arg')
# gotopt2:generated:end
`,
		},
		{
			name: "Basic with prefix",
			args: []string{"-foo=bar", "arg"},
			input: `
prefix: "some_prefix_"
flags:
- name: "foo"
  help: "This is foo"
  type: string
`,
			expected: `# gotopt2:generated:begin
some_prefix_gotopt2_foo='bar'
some_prefix_gotopt2_args__=('arg')
# gotopt2:generated:end
`,
		},
		{
			name: "Basic with ALL_CAPS",
			args: []string{"-foo=bar", "arg"},
			input: `
ALL_CAPS: true
flags:
- name: "foo"
  help: "This is foo"
  type: string
- name: "baz"
  help: "This is baz"
  type: string
  default: "value"
`,
			expected: `# gotopt2:generated:begin
GOTOPT2_BAZ='value'
GOTOPT2_FOO='bar'
GOTOPT2_ARGS__=('arg')
# gotopt2:generated:end
`,
		},
		{
			name: "Unknown flag value",
			args: []string{"-foo=bar"},
			input: `
flags:
- name: "baz"
  help: "This is baz"
  default: "default_value"
  type: string
`,
			wantError: fmt.Errorf("not defined: -foo"),
		},
		{
			name: "Bool True",
			args: []string{"--foo"},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo='true'
# gotopt2:generated:end
`,
		},
		{
			name: "Hyphen in flag name",
			args: []string{"--foo-bar"},
			input: `
flags:
- name: "foo-bar"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo_bar='true'
# gotopt2:generated:end
`,
		},
		{
			name: "Arg with hyphen",
			args: []string{"--", "--foo"},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo=''
gotopt2_args__=('--foo')
# gotopt2:generated:end
`,
		},
		{
			name: "Bool False",
			args: []string{},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo=''
# gotopt2:generated:end
`,
		},
		{
			name: "Bool False with custom value for false",
			args: []string{},
			input: `
falseValue: "false"
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo='false'
# gotopt2:generated:end
`,
		},
		{
			name: "Bool True with custom value for true",
			args: []string{"--foo"},
			input: `
trueValue: "on"
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo='on'
# gotopt2:generated:end
`,
		},
		{
			name: "Bool True explicit with custom value for true",
			args: []string{"--foo=true"},
			input: `
trueValue: "on"
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo='on'
# gotopt2:generated:end
`,
		},
		{
			name: "Bool False with custom value for true (should output empty by default without falseValue)",
			args: []string{},
			input: `
trueValue: "on"
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo=''
# gotopt2:generated:end
`,
		},
		{
			name: "Bool with arg",
			args: []string{"--foo", "file1", "file2"},
			input: `
flags:
- name: "foo"
  help: "This is foo"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo='true'
gotopt2_args__=('file1' 'file2')
# gotopt2:generated:end
`,
		},
		{
			name: "One of each",
			args: []string{
				"--strarg", "foo",
				"--strarg2=bar",
				"--intarg=10",
				"--boolarg=true",
				"param1",
				"param2",
			},
			input: `
flags:
- name: "strarg"
  type: string
- name: "strarg2"
  type: string
- name: "intarg"
  type: int
- name: "boolarg"
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_boolarg='true'
gotopt2_intarg='10'
gotopt2_strarg2='bar'
gotopt2_strarg='foo'
gotopt2_args__=('param1' 'param2')
# gotopt2:generated:end
`,
		},
		{
			name: "Command Injection",
			args: []string{"--strarg", "$(echo hacked)", "`rm -rf /`", "a'b"},
			input: `
flags:
- name: "strarg"
  type: string
`,
			expected: `# gotopt2:generated:begin
gotopt2_strarg='$(echo hacked)'
gotopt2_args__=('` + "`" + `rm -rf /` + "`" + `' 'a'"'"'b')
# gotopt2:generated:end
`,
		},
		{
			name: "Command Injection via configuration",
			args: []string{"-foo;echo INJECTED=bar", "arg"},
			input: `
prefix: "x;echo INJECTED;"
declaration: "declare;echo INJECTED"
flags:
- name: "foo;echo INJECTED"
  type: string
`,
			expected: `# gotopt2:generated:begin
declareecho INJECTED xechoINJECTEDgotopt2_fooechoINJECTED='bar'
declareecho INJECTED xechoINJECTEDgotopt2_args__=('arg')
# gotopt2:generated:end
`,
		},
		{
			name: "Invalid FType Unmarshal",
			args: []string{},
			input: `
flags:
- name: "foo"
  type: ["invalid_array"]
`,
			wantError: fmt.Errorf("not a string:"),
		},
		{
			name: "Invalid Bool default value",
			args: []string{},
			input: `
flags:
- name: "foo"
  type: bool
  default: "not_a_bool"
`,
			wantError: fmt.Errorf("not a bool value: \"not_a_bool\""),
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var b strings.Builder
			err := Run(strings.NewReader(test.input), test.args, &b)
			if err != nil {
				if test.wantError == nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !strings.Contains(err.Error(), test.wantError.Error()) {
					t.Fatalf("Run(...)=%v, want %v", err, test.wantError)
				}
			}
			actuals := strings.Split(b.String(), "\n")
			expects := strings.Split(test.expected, "\n")
			if !cmp.Equal(expects, actuals) {
				t.Errorf("diff:\n%v\nactual:\n%+v\nwant:\n%+v",
					cmp.Diff(expects, actuals), actuals, expects)
			}
		})
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      bool
		wantError error
	}{
		{
			name:      "True string",
			input:     "true",
			want:      true,
			wantError: nil,
		},
		{
			name:      "False string",
			input:     "false",
			want:      false,
			wantError: nil,
		},
		{
			name:      "Empty string",
			input:     "",
			want:      false,
			wantError: nil,
		},
		{
			name:      "Invalid string",
			input:     "invalid",
			want:      false,
			wantError: fmt.Errorf("not a bool value: %q", "invalid"),
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseBool(test.input)
			if err != nil {
				if test.wantError == nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !strings.Contains(err.Error(), test.wantError.Error()) {
					t.Fatalf("parseBool(%q)=%v, want %v", test.input, err, test.wantError)
				}
			} else if test.wantError != nil {
				t.Fatalf("expected error %v, got nil", test.wantError)
			}
			if got != test.want {
				t.Errorf("parseBool(%q) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

func TestRequiredFlags(t *testing.T) {
	const config = `flags:
- name: count
  type: int
  default: 3
  required: true
- name: quiet
  type: bool
  required: true
- name: note
  type: string
`
	for _, tt := range []struct {
		name    string
		args    []string
		missing string
	}{
		{"default is not explicit", []string{"--quiet"}, "count"},
		{"missing bool", []string{"--count=3"}, "quiet"},
		{"after separator", []string{"--quiet", "--", "--count=3"}, "count"},
		{"explicit zero and false", []string{"--quiet=false", "--count=0"}, ""},
		{"explicit default", []string{"--quiet", "--count=3"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output strings.Builder
			err := Run(strings.NewReader(config), tt.args, &output)
			if tt.missing == "" {
				if err != nil || output.Len() == 0 {
					t.Fatalf("output %q, error %v", output.String(), err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.missing) || output.Len() != 0 {
				t.Fatalf("wanted missing %s with no output, got %v and %q", tt.missing, err, output.String())
			}
		})
	}
	if err := Run(strings.NewReader(config), []string{"--help"}, &strings.Builder{}); err != flag.ErrHelp {
		t.Fatalf("help returned %v", err)
	}
}
