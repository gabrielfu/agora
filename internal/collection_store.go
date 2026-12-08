package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const DEFAULT_COLLECTION_NAME = "default"

type CollectionStore struct {
	root              string
	currentCollection string
}

func NewCollectionStore(root string) (*CollectionStore, error) {
	collectionsDir := filepath.Join(root, "collections")
	if err := os.MkdirAll(collectionsDir, 0755); err != nil && !os.IsExist(err) {
		return nil, err
	}

	c := &CollectionStore{root: root}
	collections, err := c.ListCollections()
	if err != nil {
		return nil, err
	}
	if len(collections) == 0 {
		if err := c.CreateCollection(DEFAULT_COLLECTION_NAME); err != nil {
			return nil, err
		}
		c.currentCollection = DEFAULT_COLLECTION_NAME
		return c, nil
	}
	c.currentCollection = collections[0]
	return c, nil
}

func validateCollectionName(name string) error {
	if name == "" || name == "." || name == ".." || strings.TrimSpace(name) == "" {
		return fmt.Errorf("invalid collection name %q", name)
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("invalid collection name %q", name)
	}
	return nil
}

func NewDefaultCollectionStore() (*CollectionStore, error) {
	return OpenWorkspace("")
}

func (c *CollectionStore) Root() string {
	return c.root
}

func (c *CollectionStore) SetRoot(dir string) {
	c.root = dir
}

func (c *CollectionStore) GetFirstCollection() (string, error) {
	collectionsDir := filepath.Join(c.Root(), "collections")
	entries, err := os.ReadDir(collectionsDir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		return entry.Name(), nil
	}
	return "", fmt.Errorf("no collections found")
}

func (c *CollectionStore) ListCollections() ([]string, error) {
	collectionsDir := filepath.Join(c.Root(), "collections")
	entries, err := os.ReadDir(collectionsDir)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}
	return dirs, nil
}

func (c *CollectionStore) CollectionDir(collection string) string {
	return filepath.Join(c.Root(), "collections", collection)
}

func (c *CollectionStore) CollectionExists(collection string) bool {
	_, err := os.Stat(filepath.Join(c.Root(), "collections", collection))
	return err == nil
}

func (c *CollectionStore) CreateCollection(collection string) error {
	if err := validateCollectionName(collection); err != nil {
		return err
	}
	return os.MkdirAll(c.CollectionDir(collection), 0755)
}

func (c *CollectionStore) DeleteCollection(collection string) error {
	if err := validateCollectionName(collection); err != nil {
		return err
	}
	return os.RemoveAll(c.CollectionDir(collection))
}

func (c *CollectionStore) RenameCollection(oldName, newName string) error {
	if err := validateCollectionName(newName); err != nil {
		return err
	}
	if oldName == newName {
		return nil
	}
	return os.Rename(c.CollectionDir(oldName), c.CollectionDir(newName))
}

func (c *CollectionStore) CurrentCollection() string {
	return c.currentCollection
}

func (c *CollectionStore) SetCurrentCollection(collection string) {
	c.currentCollection = collection
}

func (c *CollectionStore) CurrentCollectionDir() string {
	return c.CollectionDir(c.currentCollection)
}

func (c *CollectionStore) CurrentCollectionRequestDir() string {
	return filepath.Join(c.CurrentCollectionDir(), "requests")
}

func (c *CollectionStore) CollectionHistoryDir(collection string) string {
	return filepath.Join(c.CollectionDir(collection), "history")
}

func (c *CollectionStore) CurrentCollectionHistoryDir() string {
	return c.CollectionHistoryDir(c.currentCollection)
}
