// Package opts parses the options from the configuration.
package opts

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"

	yaml "gopkg.in/yaml.v3"
)

// Config represents the option parsing configuration
type Config struct {
	// Usage is the general usage description.
	Usage string `yaml:"usage"`
	// Header is printed before the usage description in help output.
	Header string `yaml:"header"`
	// Footer is printed after the flag descriptions in help output.
	Footer string `yaml:"footer"`
	// Flags describes each flag to be parsed and its configuration.
	Flags []Flag `yaml:"flags"`
	// FalseValue is the value to generate for a false-valued Boolean variable.
	// It is "" by default, but some scripts may find it more convenient for
	// that text to be "false", or "off" or some such.  Note that this does not
	// affect the way the user can specify the flag.
	FalseValue string `yaml:"falseValue"`
	// TrueValue is the value to generate for a true-valued Boolean variable.
	// It is "true" by default.
	TrueValue string `yaml:"trueValue"`
	// AllCaps causes the variable name to be rendered in ALL_CAPS.
	AllCaps bool `yaml:"ALL_CAPS"`
	// Prefix is prepended to the full variable name.
	Prefix string `yaml:"prefix"`
	// Declaration is the default declaration word to use.  For example
	// "readonly" or "local".
	Declaration string `yaml:"declaration"`
}

// FType is the type of the flag variable
type FType int

const (
	FTUnknown FType = iota
	FTString
	FTInt
	FTBool
	FTStringList
)

// UnmarshalYAML implements yaml.Unmarshaler
func (f *FType) UnmarshalYAML(fn func(interface{}) error) error {
	var s string
	if err := fn(&s); err != nil {
		return fmt.Errorf("not a string: %v", s)
	}
	switch s {
	case "string":
		*f = FTString
	case "bool":
		*f = FTBool
	case "int":
		*f = FTInt
	case "stringlist":
		*f = FTStringList
	default:
		*f = FTUnknown
	}
	return nil
}

// Flag represents a definition of a single flag
type Flag struct {
	Name string `yaml:"name"`
	// Short is an optional one-letter alias for Name, such as "f" for "foo".
	Short    string `yaml:"short"`
	Required bool   `yaml:"required"`
	Type     FType  `yaml:"type"`
	Help     string `yaml:"help"`
	Env      string `yaml:"env"`
	// Default value as read from the configuration.  It needs to be parsed
	// into appropriate type before proceeding.
	RawDefault string `yaml:"default"`
}

// Run parses args based on a configuration supplied in r.  w gets all the
// output.
func Run(r io.Reader, args []string, w io.Writer) error {
	c, err := ParseConfig(r)
	if err != nil {
		return err
	}
	if err := ValidateShortFlags(c); err != nil {
		return err
	}

	// Configure the flag set.
	fs, err := GenerateFlagSet(c)
	if err != nil {
		return err
	}
	if err := fs.Parse(expandShortArgs(c, args)); err != nil {
		return err
	}

	// An explicit false, zero or empty string counts as supplied.
	seen := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })

	for _, f := range c.Flags {
		if f.Env == "" || seen[f.Name] {
			continue
		}
		val, ok := os.LookupEnv(f.Env)
		if !ok || val == "" {
			continue
		}
		if err := fs.Set(f.Name, val); err != nil {
			err = fmt.Errorf("invalid value %q for env %s (flag --%s): %w", val, f.Env, f.Name, err)
			fmt.Fprintln(fs.Output(), err)
			return err
		}
		seen[f.Name] = true
	}

	for _, f := range c.Flags {
		if f.Required && !seen[f.Name] {
			err := fmt.Errorf("missing required flag --%s", f.Name)
			fmt.Fprintln(fs.Output(), err)
			return err
		}
	}

	fmt.Fprintf(w, "# gotopt2:generated:begin\n")
	wrFlags(fs, c.FalseValue, c.TrueValue, c.AllCaps, c.Prefix, c.Declaration, w)
	wrArgs(args, fs, c.Prefix, c.Declaration, c.AllCaps, w)
	fmt.Fprintf(w, "# gotopt2:generated:end\n")
	return nil
}

// ValidateShortFlags checks that configured aliases follow the one-letter
// convention and are unique within the config.
func ValidateShortFlags(c Config) error {
	seen := make(map[string]string)
	longNames := make(map[string]string)
	for _, f := range c.Flags {
		if len(f.Name) == 1 {
			longNames[f.Name] = f.Name
		}
	}
	for _, f := range c.Flags {
		if f.Short == "" {
			continue
		}
		if len(f.Short) != 1 || !((f.Short[0] >= 'a' && f.Short[0] <= 'z') || (f.Short[0] >= 'A' && f.Short[0] <= 'Z')) {
			return fmt.Errorf("short alias for --%s must be one ASCII letter", f.Name)
		}
		if previous, ok := seen[f.Short]; ok {
			return fmt.Errorf("short alias -%s is used by both --%s and --%s", f.Short, previous, f.Name)
		}
		if longName, ok := longNames[f.Short]; ok && longName != f.Name {
			return fmt.Errorf("short alias -%s for --%s conflicts with the long flag --%s", f.Short, f.Name, longName)
		}
		seen[f.Short] = f.Name
	}
	return nil
}

// expandShortArgs rewrites configured one-letter aliases to their long form.
// This lets the standard flag package retain responsibility for value parsing.
func expandShortArgs(c Config, args []string) []string {
	aliases := make(map[string]string)
	for _, f := range c.Flags {
		if f.Short != "" {
			aliases[f.Short] = f.Name
		}
	}
	if len(aliases) == 0 {
		return args
	}
	out := append([]string(nil), args...)
	for i, arg := range out {
		if arg == "--" {
			break
		}
		if len(arg) < 2 || arg[0] != '-' || arg[1] == '-' {
			continue
		}
		name, value, hasValue := strings.Cut(arg[1:], "=")
		longName, ok := aliases[name]
		if !ok {
			continue
		}
		out[i] = "--" + longName
		if hasValue {
			out[i] += "=" + value
		}
	}
	return out
}

// parseBool parses a boolean out of a string.  "" and "false" are false,
// "true" is true.
func parseBool(s string) (bool, error) {
	switch s {
	case "true":
		return true, nil
	case "false":
		fallthrough
	case "":
		return false, nil
	default: // File not found :)
		return false, fmt.Errorf("not a bool value: %q", s)
	}
}

// parseInt parses an int out of a string
func parseInt(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("flag: %q: %v", s, err)
	}
	return v, nil
}

var _ flag.Getter = (*StringListFlag)(nil)

// StringListFlag remembers string arguments
type StringListFlag struct {
	args []string
}

// Get implements flag.Getter
func (s *StringListFlag) Get() interface{} {
	return s.args
}

// Set implements flag.Getter.  The value is split on commas, leading and
// trailing whitespace is trimmed from every item, and empty items are dropped.
func (s *StringListFlag) Set(v string) error {
	if v == "" {
		return nil
	}
	var items []string
	for _, item := range strings.Split(v, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		items = append(items, item)
	}
	s.args = items
	return nil
}

// String implements flag.Getter
func (s *StringListFlag) String() string {
	q := make([]string, len(s.args))
	for i, a := range s.args {
		q[i] = ShellQuote(a)
	}
	return fmt.Sprintf("(%v)", strings.Join(q, " "))
}

func ParseConfig(r io.Reader) (Config, error) {
	d := yaml.NewDecoder(r)
	var (
		c   Config
		err error
	)
	c.TrueValue = "true"
	if err = d.Decode(&c); err != nil {
		return c, fmt.Errorf("while decoding configuration: %v", err)
	}
	return c, nil
}

func GenerateFlagSet(c Config) (*flag.FlagSet, error) {
	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fs.Usage = func() {
		if c.Header != "" {
			fmt.Fprintln(fs.Output(), c.Header)
		}
		if c.Usage != "" {
			fmt.Fprintln(fs.Output(), c.Usage)
		} else {
			fmt.Fprintln(fs.Output(), "Usage:")
		}
		fs.PrintDefaults()
		if c.Footer != "" {
			fmt.Fprintln(fs.Output(), c.Footer)
		}
	}
	for _, f := range c.Flags {
		help := f.Help
		if f.Short != "" {
			if help != "" {
				help = fmt.Sprintf("-%s, --%s: %s", f.Short, f.Name, help)
			} else {
				help = fmt.Sprintf("-%s, --%s", f.Short, f.Name)
			}
		}
		if f.Env != "" {
			if help != "" {
				help = fmt.Sprintf("%s (env: %s)", help, f.Env)
			} else {
				help = fmt.Sprintf("(env: %s)", f.Env)
			}
		}
		switch f.Type {
		case FTString:
			fs.String(f.Name, f.RawDefault, help)
		case FTBool:
			def, err := parseBool(f.RawDefault)
			if err != nil {
				return nil, fmt.Errorf("flag: %q: %v", f.Name, err)
			}
			fs.Bool(f.Name, def, help)
		case FTInt:
			def, err := parseInt(f.RawDefault)
			if err != nil {
				return nil, err
			}
			fs.Int(f.Name, def, help)
		case FTStringList:
			v := StringListFlag{}
			fs.Var(&v, f.Name, f.RawDefault)
		default:
			log.Printf("unknown value: %+v", f)
			// Skip unknown values?
		}
	}
	return fs, nil
}

// ShellQuote wraps a string in single quotes and safely escapes existing single quotes.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func sanitize(s string, allowDashAndSpace bool) string {
	var sb strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || (allowDashAndSpace && (r == '-' || r == ' ')) {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// SanitizeBashIdentifier ensures a string contains only valid characters for bash variables
func SanitizeBashIdentifier(s string) string {
	return sanitize(s, false)
}

// SanitizeEnvName ensures a string is a valid shell environment variable name.
func SanitizeEnvName(s string) string {
	return strings.TrimLeft(SanitizeBashIdentifier(s), "0123456789")
}

// SanitizeFlagName ensures a string contains only valid characters for flag names (alphanumeric, -, _)
func SanitizeFlagName(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func sanitizeBashDecl(s string) string {
	return sanitize(s, true)
}

func declLine(name, value, prefix, decl string, toUpper, quote bool) string {
	r := strings.NewReplacer("-", "_")
	name = r.Replace(name)
	name = SanitizeBashIdentifier(name)
	prefix = SanitizeBashIdentifier(prefix)
	decl = sanitizeBashDecl(decl)
	fullVarName := fmt.Sprintf("%vgotopt2_%v", prefix, name)
	if toUpper {
		fullVarName = strings.ToUpper(fullVarName)
	}
	assignment := fmt.Sprintf("%v=%s", fullVarName, ShellQuote(value))
	if !quote {
		assignment = fmt.Sprintf("%v=%v", fullVarName, value)
	}
	if decl == "" {
		return assignment
	}
	return strings.Join([]string{decl, assignment}, " ")
}

func wrFlags(fs *flag.FlagSet, falseVal string, trueVal string, toUpper bool,
	prefix string, decl string, w io.Writer) {
	// Produce the output
	var out []string
	fs.VisitAll(func(f *flag.Flag) {
		var v string
		type isbooler interface {
			IsBoolFlag() bool
		}
		if _, ok := f.Value.(isbooler); ok {
			if f.Value.String() == "true" {
				v = trueVal
			} else {
				v = falseVal
			}
		} else {
			v = f.Value.String()
		}
		name := f.Name
		quote := true
		if _, ok := f.Value.(*StringListFlag); ok {
			name = name + "__list"
			quote = false
		}
		dl := declLine(name, v, prefix, decl, toUpper, quote)
		out = append(out, dl+"\n")
	})
	// Ensure that the output is stable.
	sort.Strings(out)
	for _, s := range out {
		fmt.Fprint(w, s)
	}
}

// Quote remaining args if nonempty
func wrArgs(args []string, fs *flag.FlagSet, prefix, decl string, toUpper bool, w io.Writer) {
	if fs.NArg() == 0 {
		return
	}
	a := make([]string, 0, fs.NArg())
	for _, arg := range fs.Args() {
		a = append(a, ShellQuote(arg))
	}
	allArgs := strings.Join(a, " ")
	dl := declLine("args__", fmt.Sprintf("(%s)", allArgs), prefix, decl, toUpper, false)
	fmt.Fprintf(w, "%s\n", dl)
}
