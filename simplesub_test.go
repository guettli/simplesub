package simplesub

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func lookupMap(m map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		v, ok := m[name]

		return v, ok
	}
}

func TestSubstitute(t *testing.T) {
	t.Parallel()

	longName := "N" + strings.Repeat("x", MaxNameLen-1)
	vars := lookupMap(map[string]string{"A": "x", "b_2": "y", "EMPTY": "", longName: "long", "9": "nine"})

	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"${EMPTY}", ""},
		{"no placeholders", "no placeholders"},
		{"a: ${A}\n", "a: x\n"},
		{"${A}${b_2}", "xy"},
		{"e: '${EMPTY}'", "e: ''"},
		{"${9}", "nine"},
		{"$A, $$A, $, $(cmd), $ {A} and { stay: $", "$A, $$A, $, $(cmd), $ {A} and { stay: $"},
		{"${" + longName + "}", "long"},
		{"$${A}", "$x"},
		{"${A}\n${b_2}\n", "x\ny\n"},
		{"${A}}", "x}"},
		{"ünïcödé ${A}", "ünïcödé x"},
	} {
		got, err := Substitute([]byte(tc.in), vars)
		if err != nil || string(got) != tc.want {
			t.Errorf("%q: got %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestSubstitute_Errors(t *testing.T) {
	t.Parallel()

	in := strings.Join([]string{
		"ok: ${A} $B",
		"unset: ${UNSET}",
		"default: ${A:-x}",
		"dash: ${a-b}",
		"empty: ${}",
		"long: ${" + strings.Repeat("x", MaxNameLen+1) + "}",
		"dot: ${a.b}",
		"space: ${ A }",
		"open: ${A",
		"umlaut: ${ä}",
		"long-open: ${" + strings.Repeat("x", MaxNameLen+1),
		"end: ${",
	}, "\n")

	got, err := Substitute([]byte(in), lookupMap(map[string]string{"A": "x"}))
	if got != nil {
		t.Errorf("expected nil data, got %q", got)
	}

	var errs Errors
	if !errors.As(err, &errs) {
		t.Fatalf("expected Errors, got %T %v", err, err)
	}

	want := []Error{
		{Line: 2, Name: "UNSET"},
		{Line: 3, Placeholder: "${A:-x}"},
		{Line: 4, Placeholder: "${a-b}"},
		{Line: 5, Placeholder: "${}"},
		{Line: 6, Placeholder: "${" + strings.Repeat("x", MaxNameLen+1) + "}"},
		{Line: 7, Placeholder: "${a.b}"},
		{Line: 8, Placeholder: "${ A }"},
		{Line: 9, Placeholder: "${A"},
		{Line: 10, Placeholder: "${ä}"},
		{Line: 11, Placeholder: "${" + strings.Repeat("x", MaxNameLen+1)},
		{Line: 12, Placeholder: "${"},
	}

	if len(errs) != len(want) {
		t.Fatalf("got %d errors, want %d:\n%v", len(errs), len(want), err)
	}

	for i := range want {
		if *errs[i] != want[i] {
			t.Errorf("error %d: got %+v, want %+v", i, *errs[i], want[i])
		}
	}

	msg := err.Error()
	for _, s := range []string{
		"line 2: variable UNSET is not set",
		`line 3: invalid placeholder "${A:-x}": ${ must be followed by a name (1 to 64 characters a-z, A-Z, 0-9, _) and }`,
	} {
		if !strings.Contains(msg, s) {
			t.Errorf("missing %q in:\n%s", s, msg)
		}
	}
}

func TestSubstitute_EmptyResultIsNotNil(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"", "${EMPTY}"} {
		got, err := Substitute([]byte(in), lookupMap(map[string]string{"EMPTY": ""}))
		if err != nil || got == nil {
			t.Errorf("%q: got %#v, %v", in, got, err)
		}
	}
}

func TestErrors_Unwrap(t *testing.T) {
	t.Parallel()

	_, err := Substitute([]byte("${A}"), lookupMap(nil))

	var e *Error
	if !errors.As(err, &e) || e.Name != "A" || e.Message() != "variable A is not set" {
		t.Fatalf("got %v", err)
	}
}

func TestSubstitute_CutKeepsUTF8(t *testing.T) {
	t.Parallel()

	_, err := Substitute([]byte("${a"+strings.Repeat("ü", 60)+"}"), lookupMap(nil))

	var e *Error
	if !errors.As(err, &e) || !utf8.ValidString(e.Placeholder) || !strings.HasSuffix(e.Placeholder, "...") {
		t.Fatalf("got %v", err)
	}
}

func TestSubstitute_LongInvalidPlaceholderIsCut(t *testing.T) {
	t.Parallel()

	_, err := Substitute([]byte("${a-"+strings.Repeat("x", 200)+"}"), lookupMap(nil))

	var errs Errors
	if !errors.As(err, &errs) || len(errs) != 1 {
		t.Fatalf("expected one error, got %v", err)
	}

	if p := errs[0].Placeholder; len(p) != 2+80+3 || !strings.HasSuffix(p, "...") {
		t.Errorf("got %q", p)
	}
}

func TestSubstituteEnv(t *testing.T) {
	t.Setenv("SIMPLESUB_TEST", "v")

	got, err := SubstituteEnv([]byte("${SIMPLESUB_TEST} $HOME"))
	if err != nil || string(got) != "v $HOME" {
		t.Fatalf("got %q, %v", got, err)
	}
}
