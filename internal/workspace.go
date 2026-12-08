package internal

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	workspacesDirName      = "workspaces"
	defaultWorkspace       = "default"
	workspacePathSeparator = "--"
	maxWorkspaceNameLen    = 255
	refireDirName          = ".refire"
)

// RefireHome is the directory that holds every workspace.
// REFIRE_HOME overrides it. An empty REFIRE_HOME means $HOME/.refire.
func RefireHome() (string, error) {
	if dir := os.Getenv("REFIRE_HOME"); dir != "" {
		return filepath.Abs(dir)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, refireDirName), nil
}

// OpenWorkspace opens the collection store for a workspace.
// An empty project uses the default workspace. Otherwise project is a
// directory that names the workspace. Files are stored under RefireHome,
// not in project.
func OpenWorkspace(project string) (*CollectionStore, error) {
	home, err := RefireHome()
	if err != nil {
		return nil, err
	}
	root, err := workspaceDir(home, project)
	if err != nil {
		return nil, err
	}
	legacy, removeLegacy, err := legacyWorkspaceRoot(project)
	if err != nil {
		return nil, err
	}
	if err := relocateCollections(legacy, root, removeLegacy); err != nil {
		return nil, err
	}
	return NewCollectionStore(root)
}

func workspaceDir(home, project string) (string, error) {
	if project == "" {
		return filepath.Join(home, workspacesDirName, defaultWorkspace), nil
	}
	abs, err := canonicalProjectPath(project)
	if err != nil {
		return "", err
	}
	parts, err := workspacePathParts(abs)
	if err != nil {
		return "", err
	}
	name, err := workspaceFolderName(parts)
	if err != nil {
		return "", err
	}
	return filepath.Join(home, workspacesDirName, name), nil
}

// workspaceFolderName flattens an absolute path into one directory name.
// /home/user/code/my-api becomes --home--user--code--my-api.
func workspaceFolderName(parts []string) (string, error) {
	name := workspacePathSeparator + strings.Join(parts, workspacePathSeparator)
	if len(name) > maxWorkspaceNameLen {
		return "", fmt.Errorf("workspace path is too long")
	}
	return name, nil
}

func canonicalProjectPath(project string) (string, error) {
	abs, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return filepath.Clean(abs), nil
	}
	return filepath.Clean(resolved), nil
}

func workspacePathParts(abs string) ([]string, error) {
	vol := filepath.VolumeName(abs)
	rest := abs
	var parts []string
	if vol != "" {
		rest = strings.TrimPrefix(abs, vol)
		volParts, err := splitSafePath(vol)
		if err != nil {
			return nil, err
		}
		parts = append(parts, volParts...)
	}
	restParts, err := splitSafePath(rest)
	if err != nil {
		return nil, err
	}
	parts = append(parts, restParts...)
	if len(parts) == 0 {
		return nil, fmt.Errorf("invalid workspace path %q", abs)
	}
	return parts, nil
}

func splitSafePath(path string) ([]string, error) {
	raw := strings.FieldsFunc(path, func(r rune) bool {
		return r == '/' || r == '\\' || r == ':'
	})
	parts := make([]string, 0, len(raw))
	for _, part := range raw {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			return nil, fmt.Errorf("invalid workspace path %q", path)
		}
		parts = append(parts, part)
	}
	return parts, nil
}

// legacyWorkspaceRoot is the pre-workspace location of collections.
// The default workspace used to live directly in the home directory.
// A project workspace used to live in <project>/.refire.
func legacyWorkspaceRoot(project string) (string, bool, error) {
	if project == "" {
		home, err := RefireHome()
		if err != nil {
			return "", false, err
		}
		return home, false, nil
	}
	abs, err := canonicalProjectPath(project)
	if err != nil {
		return "", false, err
	}
	return filepath.Join(abs, refireDirName), true, nil
}

// relocateCollections moves collections from a legacy root into destRoot.
// Existing collections at the destination are left untouched. When
// removeLegacyRootIfEmpty is set, the legacy directory is removed after a
// move if nothing else remains in it.
func relocateCollections(legacyRoot, destRoot string, removeLegacyRootIfEmpty bool) error {
	src := filepath.Join(legacyRoot, "collections")
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	dst := filepath.Join(destRoot, "collections")
	if _, err := os.Stat(dst); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(destRoot, 0755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		if err := copyDir(src, dst); err != nil {
			_ = os.RemoveAll(dst)
			return err
		}
		if err := os.RemoveAll(src); err != nil {
			return err
		}
	}
	if removeLegacyRootIfEmpty {
		_ = os.Remove(legacyRoot)
	}
	return nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot migrate %s", path)
		}
		return copyFile(path, target, info.Mode().Perm())
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
