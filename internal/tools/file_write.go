package tools

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gocode/internal/fsretry"
)

// existingFile is what a write needs to know about the file it replaces.
type existingFile struct {
	content string
	mode    fs.FileMode
	exists  bool
}

const maxEditableBytes = 8 << 20

// resolveWritePath restricts native mutations even if a caller uses a tool
// directly. Git's internal metadata is not a project source file.
func resolveWritePath(env Env, path string) (string, error) {
	abs, err := resolvePath(env, path)
	if err != nil {
		return "", err
	}
	if !InProject(env, abs) {
		return "", errors.New("the destination must be inside the project")
	}
	for _, target := range []string{abs, resolveExisting(abs)} {
		for _, part := range strings.FieldsFunc(target, func(r rune) bool { return r == '/' || r == '\\' }) {
			if strings.EqualFold(part, ".git") {
				return "", errors.New("Git metadata is not writable through file tools")
			}
		}
	}
	return abs, nil
}

// fileDestination holds a handle to the project root for the actual
// filesystem operation, rather than re-opening a previously checked path.
type fileDestination struct {
	root *os.Root
	rel  string
}

func openDestination(env Env, abs string) (fileDestination, error) {
	abs, err := resolveWritePath(env, abs)
	if err != nil {
		return fileDestination{}, err
	}
	path := resolveExisting(abs)
	rel, err := filepath.Rel(resolveExisting(env.WorkDir), path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return fileDestination{}, errors.New("invalid project file destination")
	}
	root, err := os.OpenRoot(env.WorkDir)
	return fileDestination{root: root, rel: rel}, err
}

func loadExisting(env Env, abs string) (existingFile, error) {
	dest, err := openDestination(env, abs)
	if err != nil {
		return existingFile{}, err
	}
	defer dest.root.Close()
	return dest.readExisting()
}

func (dest fileDestination) readExisting() (existingFile, error) {
	info, err := dest.root.Stat(dest.rel)
	if os.IsNotExist(err) {
		return existingFile{mode: 0o644}, nil
	}
	if err != nil {
		return existingFile{}, err
	}
	if info.IsDir() {
		return existingFile{}, &fs.PathError{Op: "write", Path: dest.rel, Err: errIsDirectory}
	}
	if !info.Mode().IsRegular() {
		return existingFile{}, errors.New("only regular files can be edited")
	}
	if info.Size() > maxEditableBytes {
		return existingFile{}, errors.New("file is too large for the text editing tool")
	}
	f, err := dest.root.Open(dest.rel)
	if err != nil {
		return existingFile{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxEditableBytes+1))
	if err != nil {
		return existingFile{}, err
	}
	if len(data) > maxEditableBytes || looksBinary(data) {
		return existingFile{}, &fs.PathError{Op: "edit", Path: dest.rel, Err: errBinaryFile}
	}
	return existingFile{content: string(data), mode: info.Mode().Perm(), exists: true}, nil
}

func (dest fileDestination) stage(mode fs.FileMode) (*os.File, string, error) {
	dir := filepath.Dir(dest.rel)
	if err := dest.root.MkdirAll(dir, 0o755); err != nil {
		return nil, "", err
	}
	path := filepath.Join(dir, ".gocode-write-"+rand.Text())
	f, err := dest.root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	return f, path, err
}

// writeText atomically replaces the directory entry, not the inode. That
// matters for hard links and for failures during a write.
func writeText(ctx context.Context, env Env, abs, content string, before existingFile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dest, err := openDestination(env, abs)
	if err != nil {
		return err
	}
	defer dest.root.Close()
	f, temp, err := dest.stage(before.mode)
	if err != nil {
		return explainWriteError(err)
	}
	defer dest.root.Remove(temp)
	if _, err = io.WriteString(f, content); err == nil {
		err = f.Chmod(before.mode)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return explainWriteError(err)
	}
	current, err := dest.readExisting()
	if err != nil {
		return err
	}
	if current != before {
		return errors.New("the file changed before it could be written; read it again")
	}
	return explainWriteError(fsretry.Do(func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return dest.root.Rename(temp, dest.rel)
	}))
}

// fileDiff renders the change to the file at abs as a unified diff with
// paths shown relative to the project root.
func fileDiff(env Env, abs string, before existingFile, after string) string {
	name := displayPath(env, abs)
	oldName := "a/" + name
	if !before.exists {
		oldName = "/dev/null"
	}
	return unifiedDiff(oldName, "b/"+name, before.content, after)
}

// explainWriteError adds what the model can do about a refused write, so
// it doesn't retry the same way or fall back to writing through the shell.
func explainWriteError(err error) error {
	if !errors.Is(err, fs.ErrPermission) {
		return err
	}
	return fmt.Errorf("%w. The file may be read-only, open in a program that locks it, or in a folder the system "+
		"protects (Windows' Controlled Folder Access blocks unknown apps from Documents and Desktop). "+
		"Tell the user; writing through the shell will fail the same way", err)
}
