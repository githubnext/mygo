// Package cli runs mygo-automation's commands in the calling process: Run takes the arguments the command takes
// and writes what it writes. A Go program that drives an app many times (an end-to-end test) calls it rather
// than starting the command for each step, which on a Mac with an endpoint-security agent costs tens to hundreds
// of milliseconds a time. Calls for different sessions may run at once.
package cli

import (
	"io"

	"github.com/egoist/mygo/internal/automationcli"
)

// Run runs mygo-automation with args (its command and flags, as on its command line), reading stdin and writing
// stdout and stderr as the command does, and returns the exit status the command would.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return automationcli.Run(args, stdin, stdout, stderr, automationcli.Options{})
}
