package simplesub_test

import (
	"fmt"

	"github.com/guettli/simplesub"
)

func ExampleSubstitute() {
	vars := map[string]string{"CLUSTER": "prod"}
	lookup := func(name string) (string, bool) {
		v, ok := vars[name]

		return v, ok
	}

	out, err := simplesub.Substitute([]byte("cluster: ${CLUSTER}\nscript: echo $HOME\n"), lookup)
	if err != nil {
		panic(err)
	}

	fmt.Print(string(out))

	_, err = simplesub.Substitute([]byte("a: ${UNSET}\nb: ${X:-default}\n"), lookup)
	fmt.Println(err)

	// Output:
	// cluster: prod
	// script: echo $HOME
	// line 1: variable UNSET is not set
	// line 2: invalid placeholder "${X:-default}": ${ must be followed by a name (1 to 64 characters a-z, A-Z, 0-9, _) and }
}
