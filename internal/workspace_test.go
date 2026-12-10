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
