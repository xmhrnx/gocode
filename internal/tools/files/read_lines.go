package filetools

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"gocode/internal/tools"
)

// checkReadable explains why abs cannot be read as text, or returns "".
func checkReadable(abs string) string {
	info, err := os.Stat(abs)
	if os.IsNotExist(err) {
		return fmt.Sprintf("file not found: %s", abs)
	}
	if err != nil {
		return err.Error()
	}
	if info.IsDir() {
		return fmt.Sprintf("%s is a directory, not a file; use list_dir to see its contents", abs)
	}
	binary, err := fileLooksBinary(abs)
	if err != nil {
		return err.Error()
	}
	if binary {
		return fmt.Sprintf("%s looks like a binary file (it contains NUL bytes); read_file only shows text", abs)
	}
	return ""
}

// numberedLines stops at the page boundary instead of scanning to EOF.
// The byte limit applies at a line boundary so the next offset is accurate.
func numberedLines(ctx context.Context, r io.Reader, offset, limit, budget int) (string, error) {
	reader := bufio.NewReader(r)
	var out strings.Builder
	for n := 1; ; n++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		line, err := readLinePrefix(reader)
		if err != nil && err != io.EOF {
			return "", err
		}
		if line == "" && err == io.EOF {
			switch {
			case n == 1:
				return "(empty file)", nil
			case n <= offset:
				return "", fmt.Errorf("offset %d is past the end of the file, which has %d lines", offset, n-1)
			}
			return out.String(), nil
		}
		if n < offset {
			continue
		}
		row := fmt.Sprintf("%6d\t%s\n", n, line)
		// Reserve room for the pagination footer. Always return at least
		// one line, shortened if the budget is unusually small.
		if n-offset >= limit || (n > offset && out.Len()+len(row)+96 > budget) {
			fmt.Fprintf(&out, "[showing lines %d-%d; use offset=%d to read more]", offset, n-1, n)
			return out.String(), nil
		}
		if n == offset && len(row)+96 > budget {
			row = tools.TruncateLine(strings.TrimSuffix(row, "\n"), max(8, budget-116)) + "\n"
		}
		out.WriteString(row)
	}
}

// readLinePrefix consumes a line without allocating its unbounded tail.
func readLinePrefix(r *bufio.Reader) (string, error) {
	frag, err := r.ReadSlice('\n')
	if err != bufio.ErrBufferFull {
		if len(frag) == 0 {
			return "", err
		}
		return tools.TruncateLine(strings.TrimRight(string(frag), "\r\n"), maxReadLineBytes), nil
	}
	prefix := tools.TruncateLine(string(frag[:maxReadLineBytes+1]), maxReadLineBytes)
	for err == bufio.ErrBufferFull {
		_, err = r.ReadSlice('\n')
	}
	if err == io.EOF {
		err = nil
	}
	return prefix, err
}
