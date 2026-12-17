package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// stdin is where secrets are read from; tests replace it.
var stdin io.Reader = os.Stdin

// readSecret reads one secret line from standard input. Secrets are never
// taken from arguments, which end up in shell history and `ps`.
func readSecret(what string) (string, error) {
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", usageErr("%s is read from standard input (one line); pipe it in, e.g. printf '%%s\\n' \"$SECRET\" | gonix ...", what)
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", fmt.Errorf("%s must not be empty", what)
	}
	return line, nil
}
