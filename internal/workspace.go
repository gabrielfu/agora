package internal

import (
	"fmt"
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
