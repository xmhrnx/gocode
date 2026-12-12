package filetools

import (
	"fmt"
	"strings"
)

// applyEdit replaces oldString with newString in content and returns the
// new content and the number of replacements. The exact match is tried
// first. Models frequently copy a block with slightly different
// indentation or trailing spaces, so a unique line-trimmed match and then
// a whitespace-normalized match are accepted before giving up. Ambiguous
// fuzzy matches are refused, not guessed.
func applyEdit(content, oldString, newString string, replaceAll bool) (string, int, error) {
	count := strings.Count(content, oldString)
	if count > 0 || replaceAll {
		return replaceChecked(content, oldString, newString, replaceAll)
	}
	if strings.Contains(content, "\r\n") && !strings.Contains(oldString, "\r\n") {
		lf := strings.ReplaceAll(content, "\r\n", "\n")
		updated, n, err := replaceChecked(lf, oldString, toLF(newString), false)
		if err == nil {
			return strings.ReplaceAll(updated, "\n", "\r\n"), n, nil
		}
	}
	return fuzzyEdit(content, oldString, newString)
}

func fuzzyEdit(content, oldString, newString string) (string, int, error) {
	updated, n, err := lineTrimmedEdit(content, oldString, newString)
	if err == nil {
		return updated, n, nil
	}
	if n > 1 {
		return "", 0, err
	}
	updated, n, err = normalizedSpaceEdit(content, oldString, newString)
	if err == nil {
		return updated, n, nil
	}
	if n > 1 {
		return "", 0, err
	}
	return "", 0, fmt.Errorf("old_string was not found in the file. It must match exactly, including whitespace " +
		"and indentation; read the file again and copy the text without the line-number prefixes")
}

// lineTrimmedEdit matches a block whose lines are equal after trimming
// surrounding whitespace. It replaces the original block, preserving the
// file's line ending style.
func lineTrimmedEdit(content, oldString, newString string) (string, int, error) {
	return blockEdit(content, oldString, newString, func(line string) string {
		return strings.TrimSpace(line)
	})
}

// normalizedSpaceEdit also collapses runs of inner whitespace, which
// catches copied code whose alignment differs.
func normalizedSpaceEdit(content, oldString, newString string) (string, int, error) {
	return blockEdit(content, oldString, newString, func(line string) string {
		return strings.Join(strings.Fields(line), " ")
	})
}

func blockEdit(content, oldString, newString string, normalize func(string) string) (string, int, error) {
	if oldString == "" {
		return "", 0, fmt.Errorf("old_string is empty")
	}
	contentLines := strings.Split(content, "\n")
	oldLines := strings.Split(strings.TrimSuffix(oldString, "\n"), "\n")
	if len(oldLines) == 0 {
		return "", 0, fmt.Errorf("old_string is empty")
	}
	normalizedOld := make([]string, len(oldLines))
	for i, line := range oldLines {
		normalizedOld[i] = normalize(line)
	}
	var starts []int
	for start := 0; start+len(oldLines) <= len(contentLines); start++ {
		matches := true
		for i := range oldLines {
			if normalize(contentLines[start+i]) != normalizedOld[i] {
				matches = false
				break
			}
		}
		if matches {
			starts = append(starts, start)
		}
	}
	switch {
	case len(starts) == 0:
		return "", 0, fmt.Errorf("no match")
	case len(starts) > 1:
		return "", len(starts), fmt.Errorf("old_string matches %d places in the file after ignoring indentation or spacing; include more surrounding lines to make it unique, or set replace_all to true to replace every occurrence", len(starts))
	}
	start := starts[0]
	block := strings.Join(contentLines[start:start+len(oldLines)], "\n")
	replacement := newString
	if strings.Contains(content, "\r\n") && !strings.Contains(replacement, "\r\n") {
		replacement = strings.ReplaceAll(replacement, "\n", "\r\n")
	}
	replacement = strings.TrimSuffix(replacement, "\r\n")
	replacement = strings.TrimSuffix(replacement, "\n")
	updated := strings.Replace(content, block, replacement, 1)
	return updated, 1, nil
}

// replaceChecked performs the replacement, refusing ambiguous or missing
// matches with guidance for the model.
func replaceChecked(content, oldString, newString string, replaceAll bool) (string, int, error) {
	count := strings.Count(content, oldString)
	switch {
	case count == 0:
		return "", 0, fmt.Errorf("old_string was not found in the file. It must match exactly, including whitespace " +
			"and indentation; read the file again and copy the text without the line-number prefixes")
	case count > 1 && !replaceAll:
		return "", 0, fmt.Errorf("old_string matches %d places in the file; include more surrounding lines to make "+
			"it unique, or set replace_all to true to replace every occurrence", count)
	case replaceAll:
		return strings.ReplaceAll(content, oldString, newString), count, nil
	}
	return strings.Replace(content, oldString, newString, 1), 1, nil
}

// toLF converts CRLF line endings to LF.
func toLF(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
