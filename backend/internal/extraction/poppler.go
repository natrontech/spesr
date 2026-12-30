package extraction

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
)

// maxPages is how many pages of a PDF are read, since the total of a receipt is never far in
const maxPages = "3"

// limited runs its arguments with at most 512 MB of address space and 10 seconds of CPU time
// macOS can't limit the address space, so there the command runs without that limit
const limited = `ulimit -t 10; ulimit -v 524288 2>/dev/null; exec "$@"`

// rendering lets only one Poppler process run at a time, since a crafted PDF may use up all it is allowed to
var rendering = make(chan struct{}, 1)

// poppler runs one of Poppler's tools on a PDF and returns its output
func poppler(ctx context.Context, pdf []byte, command ...string) ([]byte, error) {
	select {
	case rendering <- struct{}{}:
		defer func() { <-rendering }()
	case <-ctx.Done():
		return nil, fmt.Errorf("failed to wait for other PDFs: %w", ctx.Err())
	}

	// #nosec G204 -- the callers pass constants and a folder they created
	cmd := exec.CommandContext(ctx, "sh", append([]string{"-c", limited, "sh"}, command...)...)
	// The API key and the other settings are none of its business
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	cmd.Stdin = bytes.NewReader(pdf)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run %s: %w", command[0], err)
	}
	return out, nil
}
