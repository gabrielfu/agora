package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRefireHomeUsesEnvOrUserHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("REFIRE_HOME", "")
	got, err := RefireHome()
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(home, ".refire") {
		t.Fatalf("home %s", got)
	}

	override := filepath.Join(t.TempDir(), "custom")
	t.Setenv("REFIRE_HOME", override)
	got, err = RefireHome()
	if err != nil {
		t.Fatal(err)
	}
	if got != override {
		t.Fatalf("override %s", got)
	}
}

func TestRefireHomeResolvesRelativeOverride(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	defer func() { _ = os.Chdir(wd) }()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REFIRE_HOME", "refire-data")
	got, err := RefireHome()
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(dir, "refire-data") {
		t.Fatalf("relative home %s", got)
	}
}

func TestWorkspaceDirSeparatesProjectsFromDefault(t *testing.T) {
	home := t.TempDir()
	def, err := workspaceDir(home, "")
	if err != nil {
		t.Fatal(err)
	}
	if def != filepath.Join(home, "workspaces", "default") {
		t.Fatalf("default %s", def)
	}

	first := t.TempDir()
	second := t.TempDir()
	firstDir, err := workspaceDir(home, first)
	if err != nil {
		t.Fatal(err)
	}
	secondDir, err := workspaceDir(home, second)
	if err != nil {
		t.Fatal(err)
	}
	if firstDir == secondDir || firstDir == def {
		t.Fatalf("dirs %s %s %s", def, firstDir, secondDir)
	}
	parent := filepath.Join(home, "workspaces")
	rel, err := filepath.Rel(parent, firstDir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rel, string(filepath.Separator)) || !strings.HasPrefix(rel, "--") {
		t.Fatalf("project workspace %s", firstDir)
	}
}

func TestWorkspaceDirFlattensAbsolutePath(t *testing.T) {
	home := t.TempDir()
	got, err := workspaceDir(home, "/home/user/code/my-api")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "workspaces", "--home--user--code--my-api")
	if got != want {
		t.Fatalf("dir %s want %s", got, want)
	}
}

func TestRelativeAndAbsoluteProjectShareWorkspace(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	absDir, err := workspaceDir(home, project)
	if err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	if err := os.Chdir(project); err != nil {
		t.Fatal(err)
	}
	relDir, err := workspaceDir(home, ".")
	if err != nil {
		t.Fatal(err)
	}
	if absDir != relDir {
		t.Fatalf("abs %s rel %s", absDir, relDir)
	}
}

func TestSymlinkedProjectUsesTargetPath(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(project, link); err != nil {
		t.Fatal(err)
	}
	target, err := workspaceDir(home, project)
	if err != nil {
		t.Fatal(err)
	}
	viaLink, err := workspaceDir(home, link)
	if err != nil {
		t.Fatal(err)
	}
	if target != viaLink {
		t.Fatalf("target %s link %s", target, viaLink)
	}
}

func TestOpenWorkspaceDoesNotWriteIntoProject(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("REFIRE_HOME", home)
	store, err := OpenWorkspace(project)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, ".refire")); !os.IsNotExist(err) {
		t.Fatalf("project .refire err %v", err)
	}
	want, err := workspaceDir(home, project)
	if err != nil {
		t.Fatal(err)
	}
	if store.Root() != want {
		t.Fatalf("root %s want %s", store.Root(), want)
	}
	info, err := os.Stat(store.CollectionDir(DEFAULT_COLLECTION_NAME))
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("default collection missing")
	}
}

func TestOpenWorkspaceMigratesLegacyDefaultCollections(t *testing.T) {
	home := t.TempDir()
	t.Setenv("REFIRE_HOME", home)
	legacy := filepath.Join(home, "collections", "default", "saved")
	if err := os.MkdirAll(filepath.Dir(legacy), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("id: saved\n"), 0644); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(home, "notes.txt")
	if err := os.WriteFile(keep, []byte("keep\n"), 0644); err != nil {
		t.Fatal(err)
	}

	store, err := OpenWorkspace("")
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(store.Root(), "collections", "default", "saved")
	if _, err := os.Stat(moved); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "collections")); !os.IsNotExist(err) {
		t.Fatalf("legacy collections err %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal(err)
	}
	if store.Root() != filepath.Join(home, "workspaces", "default") {
		t.Fatalf("root %s", store.Root())
	}
}

func TestOpenWorkspaceMigratesProjectDotRefire(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("REFIRE_HOME", home)
	legacy := filepath.Join(project, ".refire", "collections", "default", "saved")
	if err := os.MkdirAll(filepath.Dir(legacy), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("id: saved\n"), 0644); err != nil {
		t.Fatal(err)
	}

	store, err := OpenWorkspace(project)
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(store.Root(), "collections", "default", "saved")
	data, err := os.ReadFile(moved)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "id: saved\n" {
		t.Fatalf("data %q", data)
	}
	if _, err := os.Stat(filepath.Join(project, ".refire")); !os.IsNotExist(err) {
		t.Fatalf("project .refire err %v", err)
	}
}

func TestProjectMigrationKeepsForeignFiles(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("REFIRE_HOME", home)
	legacyRoot := filepath.Join(project, ".refire")
	legacy := filepath.Join(legacyRoot, "collections", "default", "saved")
	if err := os.MkdirAll(filepath.Dir(legacy), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("id: saved\n"), 0644); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(legacyRoot, "notes.txt")
	if err := os.WriteFile(note, []byte("keep\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := OpenWorkspace(project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(note); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(legacyRoot, "collections")); !os.IsNotExist(err) {
		t.Fatalf("legacy collections err %v", err)
	}
}

func TestMigrationDoesNotReplaceExistingWorkspace(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("REFIRE_HOME", home)
	root, err := workspaceDir(home, project)
	if err != nil {
		t.Fatal(err)
	}
	current := filepath.Join(root, "collections", "default", "current")
	if err := os.MkdirAll(filepath.Dir(current), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(current, []byte("new\n"), 0644); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(project, ".refire", "collections", "default", "saved")
	if err := os.MkdirAll(filepath.Dir(legacy), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("old\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := OpenWorkspace(project); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new\n" {
		t.Fatalf("current %q", data)
	}
	old, err := os.ReadFile(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != "old\n" {
		t.Fatalf("legacy %q", old)
	}
}

func TestCopyDirFallbackCopiesCollections(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "collections")
	file := filepath.Join(src, "default", "saved")
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("id: saved\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := copyDir(src, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "default", "saved"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "id: saved\n" {
		t.Fatalf("copied %q", data)
	}
}

func TestWorkspacePathEncoding(t *testing.T) {
	parts, err := workspacePathParts("/home/user/code/my-api")
	if err != nil {
		t.Fatal(err)
	}
	name, err := workspaceFolderName(parts)
	if err != nil {
		t.Fatal(err)
	}
	if name != "--home--user--code--my-api" {
		t.Fatalf("name %s", name)
	}
	windowsParts, err := workspacePathParts(`C:\Users\me\proj`)
	if err != nil {
		t.Fatal(err)
	}
	windowsName, err := workspaceFolderName(windowsParts)
	if err != nil {
		t.Fatal(err)
	}
	if windowsName != "--C--Users--me--proj" {
		t.Fatalf("windows name %s", windowsName)
	}
	if _, err := workspacePathParts("/"); err == nil {
		t.Fatal("expected filesystem root to be rejected")
	}
	long := strings.Repeat("a", 200)
	if _, err := workspaceFolderName([]string{long, long}); err == nil {
		t.Fatal("expected a too-long workspace name to be rejected")
	}
	if _, err := splitSafePath(".."); err == nil {
		t.Fatal("expected error")
	}
	leaf := filepath.Join(t.TempDir(), "sub", "leaf")
	if err := os.MkdirAll(leaf, 0755); err != nil {
		t.Fatal(err)
	}
	messy := filepath.Join(leaf, "..", "..", "sub", "leaf")
	cleaned, err := canonicalProjectPath(messy)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(leaf)
	if err != nil {
		t.Fatal(err)
	}
	if cleaned != want {
		t.Fatalf("cleaned %s want %s", cleaned, want)
	}
}
