package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// File store of a single collection
type RequestFileStore struct {
	root string
}

func NewRequestFileStore(root string) (*RequestFileStore, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	return &RequestFileStore{root: root}, nil
}

func (r *RequestFileStore) calcRequestFilename(id string) string {
	return filepath.Join(r.root, id)
}

func validateRequestID(id string) error {
	if id == "" || len(id) > 128 {
		return fmt.Errorf("invalid request id %q", id)
	}
	for _, ch := range id {
		switch {
		case ch >= 'a' && ch <= 'z':
		case ch >= 'A' && ch <= 'Z':
		case ch >= '0' && ch <= '9':
		case ch == '-' || ch == '_':
		default:
			return fmt.Errorf("invalid request id %q", id)
		}
	}
	if id == "." || id == ".." {
		return fmt.Errorf("invalid request id %q", id)
	}
	return nil
}

func readRequestFile(filename string) (Request, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Request{}, err
	}

	var req Request
	if err := yaml.Unmarshal(data, &req); err != nil {
		return Request{}, err
	}
	return req, nil
}

func (r *RequestFileStore) calcCatalogFilename() string {
	return filepath.Join(r.root, ".catalog")
}

func (r *RequestFileStore) readCatalogFile() (catalog []string, exists bool, err error) {
	data, err := os.ReadFile(r.calcCatalogFilename())
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if err := yaml.Unmarshal(data, &catalog); err != nil {
		return nil, true, err
	}
	if catalog == nil {
		catalog = []string{}
	}
	return catalog, true, nil
}

func (r *RequestFileStore) readAllRequests() (map[string]Request, []string, error) {
	rawEntries, err := os.ReadDir(r.root)
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[string]Request)
	var order []string
	for _, entry := range rawEntries {
		if entry.IsDir() || entry.Name() == ".catalog" || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		req, err := readRequestFile(filepath.Join(r.root, entry.Name()))
		if err != nil {
			return nil, nil, err
		}
		if req.ID == "" {
			req.ID = entry.Name()
		}
		if _, seen := byID[req.ID]; seen {
			continue
		}
		byID[req.ID] = req
		order = append(order, req.ID)
	}
	return byID, order, nil
}

func orderRequests(byID map[string]Request, fileOrder, catalog []string) []Request {
	seen := make(map[string]bool, len(byID))
	ordered := make([]Request, 0, len(byID))
	for _, id := range catalog {
		req, ok := byID[id]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ordered = append(ordered, req)
	}
	for _, id := range fileOrder {
		if seen[id] {
			continue
		}
		seen[id] = true
		ordered = append(ordered, byID[id])
	}
	return ordered
}

func (r *RequestFileStore) WriteCatalog(catalog []string) error {
	data, err := yaml.Marshal(catalog)
	if err != nil {
		return err
	}
	return os.WriteFile(r.calcCatalogFilename(), data, 0644)
}

func (r *RequestFileStore) ReadCatalog() ([]string, error) {
	catalog, exists, err := r.readCatalogFile()
	if err != nil {
		return nil, err
	}
	if exists {
		return catalog, nil
	}
	_, order, err := r.readAllRequests()
	if err != nil {
		return nil, err
	}
	if order == nil {
		order = []string{}
	}
	if err := r.WriteCatalog(order); err != nil {
		return nil, err
	}
	return order, nil
}

func (r *RequestFileStore) addToCatalog(id string) error {
	catalog, err := r.ReadCatalog()
	if err != nil {
		return err
	}
	for _, v := range catalog {
		if v == id {
			return nil
		}
	}
	catalog = append(catalog, id)
	return r.WriteCatalog(catalog)
}

func (r *RequestFileStore) removeFromCatalog(id string) error {
	catalog, err := r.ReadCatalog()
	if err != nil {
		return err
	}
	for i, v := range catalog {
		if v == id {
			catalog = append(catalog[:i], catalog[i+1:]...)
			return r.WriteCatalog(catalog)
		}
	}
	return nil
}

func (r *RequestFileStore) CreateRequest(req Request) error {
	if err := validateRequestID(req.ID); err != nil {
		return err
	}
	data, err := yaml.Marshal(req)
	if err != nil {
		return err
	}
	filename := r.calcRequestFilename(req.ID)
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return err
	}
	if err := r.addToCatalog(req.ID); err != nil {
		_ = os.Remove(filename)
		return err
	}
	return nil
}

func (r *RequestFileStore) GetRequest(id string) (Request, error) {
	if err := validateRequestID(id); err != nil {
		return Request{}, err
	}
	return readRequestFile(r.calcRequestFilename(id))
}

func (r *RequestFileStore) ListRequests() ([]Request, error) {
	byID, fileOrder, err := r.readAllRequests()
	if err != nil {
		return nil, err
	}
	catalog, exists, err := r.readCatalogFile()
	if err != nil {
		return nil, err
	}
	if !exists {
		catalog = fileOrder
		if catalog == nil {
			catalog = []string{}
		}
		if err := r.WriteCatalog(catalog); err != nil {
			return nil, err
		}
	}
	return orderRequests(byID, fileOrder, catalog), nil
}

func (r *RequestFileStore) UpdateRequest(req Request) error {
	return r.CreateRequest(req)
}

func (r *RequestFileStore) DeleteRequest(id string) error {
	if err := validateRequestID(id); err != nil {
		return err
	}
	filename := r.calcRequestFilename(id)
	if err := os.Remove(filename); err != nil {
		return err
	}
	return r.removeFromCatalog(id)
}
