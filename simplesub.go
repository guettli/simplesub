// Package simplesub replaces ${NAME} placeholders with values, for example
// with environment variables. It is strict on purpose:
//
//   - Only ${NAME} is a placeholder. $NAME, a lone $ and $(...) stay as they
//     are, so shell snippets in the input are not touched.
//   - NAME consists of 1 to MaxNameLen characters a-z, A-Z, 0-9 and _.
//   - A variable that is not set is an error. A variable set to "" is fine.
//   - ${ that is not followed by a valid NAME and } is an error, for example
//     ${A:-default}, ${a.b} or ${}. There are no defaults and no escape:
//     $${A} is $ followed by the value of A.
//
// All errors of the input are reported at once, with their line numbers.
package simplesub

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// MaxNameLen is the maximum length of NAME in ${NAME}.
const MaxNameLen = 64

// Error is one problem in the input.
type Error struct {
	// Line is the 1-based line of the placeholder.
	Line int
	// Name is the variable that is not set. It is empty for an invalid
	// placeholder.
	Name string
	// Placeholder is the invalid placeholder as written, up to the next }
	// on the same line, for example "${A:-x}"; cut to 80 bytes after ${
	// plus "...". It is empty for a variable that is not set.
	Placeholder string
}

// Error returns "line N: " and the Message.
func (e *Error) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message())
}

// Message describes the problem without the line, for callers that print
// their own position, for example "file.yaml:3: " + e.Message().
func (e *Error) Message() string {
	if e.Name != "" {
		return fmt.Sprintf("variable %s is not set", e.Name)
	}

	return fmt.Sprintf("invalid placeholder %q: ${ must be followed by a name (1 to %d characters a-z, A-Z, 0-9, _) and }",
		e.Placeholder, MaxNameLen)
}

// Errors are all problems in the input, in the order of their position.
type Errors []*Error

func (e Errors) Error() string {
	msgs := make([]string, len(e))
	for i, err := range e {
		msgs[i] = err.Error()
	}

	return strings.Join(msgs, "\n")
}

// Unwrap returns the single errors, for errors.As and errors.Is.
func (e Errors) Unwrap() []error {
	errs := make([]error, len(e))
	for i, err := range e {
		errs[i] = err
	}

	return errs
}

// Substitute replaces every ${NAME} in data with the value lookup returns
// for NAME. The result is never nil on success. If there is a problem, the
// error is of type Errors and the returned data is nil.
func Substitute(data []byte, lookup func(name string) (string, bool)) ([]byte, error) {
	var (
		out  bytes.Buffer
		errs Errors
	)

	line := 1
	rest := data

	for {
		i := bytes.Index(rest, []byte("${"))
		if i < 0 {
			out.Write(rest)

			break
		}

		line += bytes.Count(rest[:i], []byte("\n"))
		out.Write(rest[:i])
		rest = rest[i+2:]

		n := nameLen(rest)
		if n == 0 || n > MaxNameLen || n == len(rest) || rest[n] != '}' {
			errs = append(errs, &Error{Line: line, Placeholder: invalidPlaceholder(rest)})

			continue
		}

		name := string(rest[:n])
		rest = rest[n+1:]

		value, ok := lookup(name)
		if !ok {
			errs = append(errs, &Error{Line: line, Name: name})

			continue
		}

		out.WriteString(value)
	}

	if len(errs) > 0 {
		return nil, errs
	}

	if out.Len() == 0 {
		return []byte{}, nil
	}

	return out.Bytes(), nil
}

// SubstituteEnv replaces every ${NAME} in data with the environment
// variable NAME, see Substitute.
func SubstituteEnv(data []byte) ([]byte, error) {
	return Substitute(data, os.LookupEnv)
}

// nameLen returns the number of name characters at the start of b.
func nameLen(b []byte) int {
	n := 0
	for n < len(b) && isNameChar(b[n]) {
		n++
	}

	return n
}

func isNameChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

// invalidPlaceholder returns "${" and the text after it up to and including
// the next }, but not beyond the end of the line and not more than 80
// bytes, never in the middle of a UTF-8 character.
func invalidPlaceholder(rest []byte) string {
	const maxLen = 80

	end := len(rest)
	if nl := bytes.IndexByte(rest, '\n'); nl >= 0 {
		end = nl
	}

	if brace := bytes.IndexByte(rest[:end], '}'); brace >= 0 {
		end = brace + 1
	}

	suffix := ""

	if end > maxLen {
		end = maxLen
		for end > 0 && !utf8.RuneStart(rest[end]) {
			end--
		}

		suffix = "..."
	}

	return "${" + string(rest[:end]) + suffix
}
