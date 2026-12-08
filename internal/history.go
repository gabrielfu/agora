package internal

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	// MaxHistoryEntries is how many attempts each request keeps.
	MaxHistoryEntries = 20
	maxHistoryBody    = 256 * 1024
)

// HistoryEntry is one execute attempt for a saved request.
// Entries are ordered newest first. Error is set when the attempt
// produced no HTTP response. StatusCode is set when it did.
type HistoryEntry struct {
	ID         string
	At         time.Time
	Duration   time.Duration
	Method     string
	URL        string
	StatusCode int
	Error      string
	Headers    KVPairs
	Body       []byte
	Truncated  bool
}

type historyFile struct {
	ID        string    `yaml:"id"`
	At        time.Time `yaml:"at"`
	Duration  string    `yaml:"duration,omitempty"`
	Method    string    `yaml:"method,omitempty"`
	URL       string    `yaml:"url,omitempty"`
	Status    int       `yaml:"status,omitempty"`
	Error     string    `yaml:"error,omitempty"`
	Headers   KVPairs   `yaml:"headers,omitempty"`
	Body      string    `yaml:"body,omitempty"`
	Truncated bool      `yaml:"truncated,omitempty"`
}

// NewHistoryEntry builds an attempt from the request that was sent and the
// result Execute returned. A non-nil err drops the response. Bodies longer
// than 256 KiB are cut and marked truncated.
func NewHistoryEntry(method, url string, resp *Response, err error, d time.Duration) HistoryEntry {
	entry := HistoryEntry{
		ID:       RandomID(),
		At:       time.Now().UTC(),
		Duration: d,
		Method:   method,
		URL:      url,
	}
	if err != nil {
		entry.Error = err.Error()
		return entry
	}
	if resp == nil {
		return entry
	}
	entry.StatusCode = resp.StatusCode
	entry.Headers = cloneKVPairs(resp.Headers)
	body := resp.Content
	if len(body) > maxHistoryBody {
		body = body[:maxHistoryBody]
		entry.Truncated = true
	}
	entry.Body = append([]byte(nil), body...)
	return entry
}

func (e HistoryEntry) file() historyFile {
	file := historyFile{
		ID:        e.ID,
		At:        e.At.UTC(),
		Method:    e.Method,
		URL:       e.URL,
		Error:     e.Error,
		Headers:   e.Headers,
		Body:      string(e.Body),
		Truncated: e.Truncated,
	}
	if e.Error == "" {
		file.Status = e.StatusCode
	}
	if e.Duration > 0 {
		file.Duration = e.Duration.String()
	}
	return file
}

func entryFromFile(file historyFile) (HistoryEntry, error) {
	entry := HistoryEntry{
		ID:         file.ID,
		At:         file.At.UTC(),
		Method:     file.Method,
		URL:        file.URL,
		StatusCode: file.Status,
		Error:      file.Error,
		Headers:    file.Headers,
		Body:       []byte(file.Body),
		Truncated:  file.Truncated,
	}
	if file.Duration != "" {
		d, err := time.ParseDuration(file.Duration)
		if err != nil {
			return HistoryEntry{}, err
		}
		entry.Duration = d
	}
	return entry, nil
}

// HistoryFileStore is one collection's response history.
// root is the collection's history directory:
// <workspace>/collections/<name>/history/<request-id>/<entry-id>.
type HistoryFileStore struct {
	root string
}

func NewHistoryFileStore(root string) (*HistoryFileStore, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	return &HistoryFileStore{root: root}, nil
}

func (s *HistoryFileStore) requestDir(requestID string) string {
	return filepath.Join(s.root, requestID)
}

// Append writes entry and drops the oldest attempts past MaxHistoryEntries.
func (s *HistoryFileStore) Append(requestID string, entry HistoryEntry) error {
	if err := validateRequestID(requestID); err != nil {
		return err
	}
	if err := validateRequestID(entry.ID); err != nil {
		return err
	}
	dir := s.requestDir(requestID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := yaml.Marshal(entry.file())
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, entry.ID), data, 0644); err != nil {
		return err
	}
	return s.prune(requestID)
}

// List returns attempts newest first, at most MaxHistoryEntries.
// A missing directory is an empty list. A file that does not parse is skipped.
func (s *HistoryFileStore) List(requestID string) ([]HistoryEntry, error) {
	if err := validateRequestID(requestID); err != nil {
		return nil, err
	}
	entries, err := s.readAll(requestID)
	if err != nil {
		return nil, err
	}
	if len(entries) > MaxHistoryEntries {
		return entries[:MaxHistoryEntries], nil
	}
	return entries, nil
}

// DeleteRequest removes every attempt for requestID.
// A missing directory is not an error.
func (s *HistoryFileStore) DeleteRequest(requestID string) error {
	if err := validateRequestID(requestID); err != nil {
		return err
	}
	err := os.RemoveAll(s.requestDir(requestID))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *HistoryFileStore) prune(requestID string) error {
	entries, err := s.readAll(requestID)
	if err != nil {
		return err
	}
	if len(entries) <= MaxHistoryEntries {
		return nil
	}
	dir := s.requestDir(requestID)
	for _, entry := range entries[MaxHistoryEntries:] {
		if err := os.Remove(filepath.Join(dir, entry.ID)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (s *HistoryFileStore) readAll(requestID string) ([]HistoryEntry, error) {
	raw, err := os.ReadDir(s.requestDir(requestID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	entries := make([]HistoryEntry, 0, len(raw))
	for _, ent := range raw {
		if ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
			continue
		}
		if err := validateRequestID(ent.Name()); err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.requestDir(requestID), ent.Name()))
		if err != nil {
			continue
		}
		var file historyFile
		if err := yaml.Unmarshal(data, &file); err != nil {
			continue
		}
		entry, err := entryFromFile(file)
		if err != nil {
			continue
		}
		entry.ID = ent.Name()
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		if !entries[i].At.Equal(entries[j].At) {
			return entries[i].At.After(entries[j].At)
		}
		return entries[i].ID > entries[j].ID
	})
	return entries, nil
}
