package opts

import (
	"flag"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestHelpHeaderFooter(t *testing.T) {
	c, err := ParseConfig(strings.NewReader(`
header: "Example header"
usage: "Custom usage"
footer: "Example footer"
flags:
- name: verbose
  type: bool
  help: "Enable verbose output"
`))
	if err != nil {
		t.Fatal(err)
	}
	fs, err := GenerateFlagSet(c)
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	fs.SetOutput(&output)
	if err := fs.Parse([]string{"--help"}); err != flag.ErrHelp {
		t.Fatalf("Parse(--help) = %v, want %v", err, flag.ErrHelp)
	}
	want := "Example header\nCustom usage\n  -verbose\n    \tEnable verbose output\nExample footer\n"
	if diff := cmp.Diff(want, output.String()); diff != "" {
		t.Errorf("help output mismatch (-want +got):\n%s", diff)
	}
}

func TestHelpWithoutHeaderFooter(t *testing.T) {
	for _, usage := range []string{"", "Custom usage"} {
		t.Run(usage, func(t *testing.T) {
			fs, err := GenerateFlagSet(Config{Usage: usage})
			if err != nil {
				t.Fatal(err)
			}
			var output strings.Builder
			fs.SetOutput(&output)
			if err := fs.Parse([]string{"--help"}); err != flag.ErrHelp {
				t.Fatalf("Parse(--help) = %v, want %v", err, flag.ErrHelp)
			}
			want := usage + "\n"
			if usage == "" {
				want = "Usage:\n"
			}
			if diff := cmp.Diff(want, output.String()); diff != "" {
				t.Errorf("help output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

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
			name: "Short aliases",
			args: []string{"-q", "-f", "bar"},
			input: `
flags:
- name: "foo"
  short: f
  type: string
- name: "quiet"
  short: q
  type: bool
`,
			expected: `# gotopt2:generated:begin
gotopt2_foo='bar'
gotopt2_quiet='true'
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

func TestEnvVarMapping(t *testing.T) {
	const config = `flags:
- name: db-password
  type: string
  default: "guest"
  env: TEST_DB_PASSWORD
  help: "Database password"
- name: port
  type: int
  default: 8080
  env: TEST_PORT
- name: debug
  type: bool
  default: true
  env: TEST_DEBUG
- name: items
  type: stringlist
  env: TEST_ITEMS
- name: api-key
  type: string
  required: true
  env: TEST_API_KEY
`

	t.Run("fallback to env vars", func(t *testing.T) {
		t.Setenv("TEST_DB_PASSWORD", "s3cr'et")
		t.Setenv("TEST_PORT", "9090")
		t.Setenv("TEST_DEBUG", "false")
		t.Setenv("TEST_ITEMS", "one,two,three")
		t.Setenv("TEST_API_KEY", "key-123")

		var out strings.Builder
		if err := Run(strings.NewReader(config), nil, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := `# gotopt2:generated:begin
gotopt2_api_key='key-123'
gotopt2_db_password='s3cr'"'"'et'
gotopt2_debug=''
gotopt2_items__list=('one' 'two' 'three')
gotopt2_port='9090'
# gotopt2:generated:end
`
		if diff := cmp.Diff(want, out.String()); diff != "" {
			t.Errorf("Run() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("CLI flags override env vars", func(t *testing.T) {
		t.Setenv("TEST_DB_PASSWORD", "from-env")
		t.Setenv("TEST_PORT", "9090")
		t.Setenv("TEST_DEBUG", "false")
		t.Setenv("TEST_ITEMS", "a,b")
		t.Setenv("TEST_API_KEY", "env-key")

		args := []string{
			"--db-password=",
			"--port=0",
			"--debug=true",
			"--items=x,y",
			"--api-key=cli-key",
		}
		var out strings.Builder
		if err := Run(strings.NewReader(config), args, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := `# gotopt2:generated:begin
gotopt2_api_key='cli-key'
gotopt2_db_password=''
gotopt2_debug='true'
gotopt2_items__list=('x' 'y')
gotopt2_port='0'
# gotopt2:generated:end
`
		if diff := cmp.Diff(want, out.String()); diff != "" {
			t.Errorf("Run() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("unset and empty env vars fall back to defaults", func(t *testing.T) {
		t.Setenv("TEST_DB_PASSWORD", "")
		t.Setenv("TEST_PORT", "")
		t.Setenv("TEST_DEBUG", "")
		t.Setenv("TEST_ITEMS", "")
		t.Setenv("TEST_API_KEY", "k")

		var out strings.Builder
		if err := Run(strings.NewReader(config), nil, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := `# gotopt2:generated:begin
gotopt2_api_key='k'
gotopt2_db_password='guest'
gotopt2_debug='true'
gotopt2_items__list=()
gotopt2_port='8080'
# gotopt2:generated:end
`
		if diff := cmp.Diff(want, out.String()); diff != "" {
			t.Errorf("Run() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("empty env var does not satisfy required flag", func(t *testing.T) {
		t.Setenv("TEST_API_KEY", "")

		var out strings.Builder
		err := Run(strings.NewReader(config), nil, &out)
		if err == nil || !strings.Contains(err.Error(), "api-key") || out.Len() != 0 {
			t.Fatalf("wanted missing api-key with no output, got err=%v out=%q", err, out.String())
		}
	})

	t.Run("bool and int edge values from env", func(t *testing.T) {
		t.Setenv("TEST_PORT", "0")
		t.Setenv("TEST_DEBUG", "0")
		t.Setenv("TEST_API_KEY", "k")

		var out strings.Builder
		if err := Run(strings.NewReader(config), nil, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := `# gotopt2:generated:begin
gotopt2_api_key='k'
gotopt2_db_password='guest'
gotopt2_debug=''
gotopt2_items__list=()
gotopt2_port='0'
# gotopt2:generated:end
`
		if diff := cmp.Diff(want, out.String()); diff != "" {
			t.Errorf("Run() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("invalid env value returns error unless overridden by CLI", func(t *testing.T) {
		t.Setenv("TEST_PORT", "not-an-int")
		t.Setenv("TEST_API_KEY", "k")

		var out strings.Builder
		err := Run(strings.NewReader(config), nil, &out)
		if err == nil || !strings.Contains(err.Error(), "TEST_PORT") || out.Len() != 0 {
			t.Fatalf("wanted error mentioning TEST_PORT with no output, got err=%v out=%q", err, out.String())
		}

		out.Reset()
		if err := Run(strings.NewReader(config), []string{"--port=1234"}, &out); err != nil {
			t.Fatalf("CLI override should ignore invalid env var, got: %v", err)
		}
		if !strings.Contains(out.String(), "gotopt2_port='1234'") {
			t.Fatalf("expected port 1234 in output, got %q", out.String())
		}
	})

	t.Run("invalid bool env value returns error", func(t *testing.T) {
		t.Setenv("TEST_DEBUG", "maybe")
		t.Setenv("TEST_API_KEY", "k")

		var out strings.Builder
		err := Run(strings.NewReader(config), nil, &out)
		if err == nil || !strings.Contains(err.Error(), "TEST_DEBUG") || out.Len() != 0 {
			t.Fatalf("wanted error mentioning TEST_DEBUG with no output, got err=%v out=%q", err, out.String())
		}
	})

	t.Run("positional args after separator do not mask env var", func(t *testing.T) {
		t.Setenv("TEST_DB_PASSWORD", "from-env")
		t.Setenv("TEST_API_KEY", "k")

		var out strings.Builder
		if err := Run(strings.NewReader(config), []string{"--", "--db-password=pos"}, &out); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out.String(), "gotopt2_db_password='from-env'") {
			t.Errorf("expected env value in output, got %q", out.String())
		}
		if !strings.Contains(out.String(), "gotopt2_args__=('--db-password=pos')") {
			t.Errorf("expected positional arg in output, got %q", out.String())
		}
	})

	t.Run("help includes env var name and ignores invalid env", func(t *testing.T) {
		t.Setenv("TEST_PORT", "bad")
		c, err := ParseConfig(strings.NewReader(config))
		if err != nil {
			t.Fatalf("ParseConfig: %v", err)
		}
		fs, err := GenerateFlagSet(c)
		if err != nil {
			t.Fatalf("GenerateFlagSet: %v", err)
		}
		var helpBuf strings.Builder
		fs.SetOutput(&helpBuf)
		if err := fs.Parse([]string{"--help"}); err != flag.ErrHelp {
			t.Fatalf("expected flag.ErrHelp, got %v", err)
		}
		if !strings.Contains(helpBuf.String(), "(env: TEST_DB_PASSWORD)") {
			t.Errorf("help output missing env var hint: %q", helpBuf.String())
		}
	})
}

func TestSanitizeEnvName(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"DB_PASSWORD", "DB_PASSWORD"},
		{"_MY_VAR_2", "_MY_VAR_2"},
		{"123FOO", "FOO"},
		{"123", ""},
		{"$(evil); rm -rf /", "evilrmrf"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := SanitizeEnvName(tt.in); got != tt.want {
			t.Errorf("SanitizeEnvName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestStringListFlagSet(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "single item", input: "one", want: []string{"one"}},
		{name: "single item with whitespace", input: "  solo\t", want: []string{"solo"}},
		{name: "multiple items", input: "one,two,three", want: []string{"one", "two", "three"}},
		{name: "trims whitespace around items", input: "one, two , three ", want: []string{"one", "two", "three"}},
		{name: "trims tabs and newlines", input: "\tone\n,\ttwo\r\n, three\t", want: []string{"one", "two", "three"}},
		{name: "preserves whitespace inside items", input: " two words , another item ", want: []string{"two words", "another item"}},
		{name: "drops empty items between commas", input: "a,,b", want: []string{"a", "b"}},
		{name: "drops leading empty item", input: ",a", want: []string{"a"}},
		{name: "drops trailing empty item", input: "a,", want: []string{"a"}},
		{name: "only comma", input: ",", want: nil},
		{name: "only empty items", input: ",, ,", want: nil},
		{name: "empty string", input: "", want: nil},
		{name: "only whitespace", input: " \t ", want: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var f StringListFlag
			if err := f.Set(test.input); err != nil {
				t.Fatalf("Set(%q) error = %v", test.input, err)
			}
			if diff := cmp.Diff(test.want, f.Get().([]string)); diff != "" {
				t.Errorf("Set(%q) mismatch (-want +got):\n%s", test.input, diff)
			}
		})
	}
	t.Run("String formats trimmed items", func(t *testing.T) {
		var f StringListFlag
		if err := f.Set(" one , two words ,, three "); err != nil {
			t.Fatalf("Set error = %v", err)
		}
		if got, want := f.String(), "('one' 'two words' 'three')"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	})
}

func TestStringListRun(t *testing.T) {
	const config = `flags:
- name: "items"
  type: stringlist
  help: "Things"
  env: GOTOPT2_TEST_LIST_ITEMS
`
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "single item", value: "one", want: "('one')"},
		{name: "single item with whitespace", value: " one\t", want: "('one')"},
		{name: "multiple items", value: "one,two,three", want: "('one' 'two' 'three')"},
		{name: "trims whitespace around items", value: "one, two , three ", want: "('one' 'two' 'three')"},
		{name: "drops empty items between commas", value: "a,,b", want: "('a' 'b')"},
		{name: "drops trailing empty item", value: "a,", want: "('a')"},
		{name: "only comma", value: ",", want: "()"},
		{name: "empty", value: "", want: "()"},
	}
	paths := []string{"--flag=value", "--flag value", "env"}
	for _, test := range tests {
		for _, path := range paths {
			t.Run(test.name+"/"+path, func(t *testing.T) {
				var args []string
				switch path {
				case "--flag=value":
					t.Setenv("GOTOPT2_TEST_LIST_ITEMS", "")
					args = []string{"--items=" + test.value}
				case "--flag value":
					t.Setenv("GOTOPT2_TEST_LIST_ITEMS", "")
					args = []string{"--items", test.value}
				case "env":
					t.Setenv("GOTOPT2_TEST_LIST_ITEMS", test.value)
				}
				var out strings.Builder
				if err := Run(strings.NewReader(config), args, &out); err != nil {
					t.Fatalf("Run() error = %v", err)
				}
				want := "# gotopt2:generated:begin\ngotopt2_items__list=" + test.want + "\n# gotopt2:generated:end\n"
				if diff := cmp.Diff(want, out.String()); diff != "" {
					t.Errorf("Run() mismatch (-want +got):\n%s", diff)
				}
			})
		}
	}
}

func TestValidateShortFlags(t *testing.T) {
	tests := []struct {
		name    string
		flags   []Flag
		wantErr string
	}{
		{name: "one letter", flags: []Flag{{Name: "foo", Short: "f"}}},
		{name: "multi letter", flags: []Flag{{Name: "foo", Short: "fo"}}, wantErr: "one ASCII letter"},
		{name: "non letter", flags: []Flag{{Name: "foo", Short: "1"}}, wantErr: "one ASCII letter"},
		{name: "duplicate", flags: []Flag{{Name: "foo", Short: "f"}, {Name: "force", Short: "f"}}, wantErr: "used by both"},
		{name: "long-name collision", flags: []Flag{{Name: "foo", Short: "f"}, {Name: "f"}}, wantErr: "conflicts with the long flag"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateShortFlags(Config{Flags: tt.flags})
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateShortFlags() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("ValidateShortFlags() error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}
