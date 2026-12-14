# simplesub

simplesub replaces `${NAME}` placeholders with environment variables (or
any other values), like `envsubst`, but strict:

- **Only `${NAME}`.** `$NAME`, a lone `$` and `$(...)` stay as they are, so
  shell snippets in your files are not touched.
- **A variable that is not set is an error.** No silent empty strings. A
  variable that is set to `""` is fine.
- **NAME is 1 to 64 characters `a-z`, `A-Z`, `0-9` and `_`.** Anything else
  after `${` is an error: `${A:-default}`, `${a.b}`, `${ A }`, `${}`, a
  missing `}`. There are no defaults and no escape: `$${A}` is `$` followed
  by the value of `A`.
- **All errors at once**, with their line numbers.
- **No dependencies**, only the Go standard library.

```text
cluster: ${CLUSTER}      ->  cluster: prod
script: echo $HOME       ->  script: echo $HOME
a: ${UNSET}              ->  line 1: variable UNSET is not set
b: ${X:-default}         ->  line 2: invalid placeholder "${X:-default}": ...
```

## Usage

```terminal
go get github.com/guettli/simplesub
```

```go
// environment variables
out, err := simplesub.SubstituteEnv(data)

// or your own values
out, err = simplesub.Substitute(data, func(name string) (string, bool) {
	v, ok := vars[name]
	return v, ok
})
```

On a problem, `err` is a `simplesub.Errors`: a list of `*simplesub.Error`
with `Line`, and `Name` (variable not set) or `Placeholder` (invalid
placeholder as written). `e.Error()` is `line N: ...`, `e.Message()` is the
same without the line, to add the file name:

```go
var errs simplesub.Errors
if errors.As(err, &errs) {
	for _, e := range errs {
		fmt.Printf("%s:%d: %s\n", path, e.Line, e.Message())
	}
}
```

## Development

[mise](https://mise.jdx.dev) installs the tools, [prek](https://prek.j178.dev)
runs the checks (tests, golangci-lint, betterleaks) as a git hook and in CI:

```terminal
mise install
prek install
prek run --all-files
```

Every merge to `main` is released as a new minor version.
