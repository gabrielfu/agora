package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const defaultRequestTimeout = 30 * time.Second

var defaultHTTPClient = &http.Client{Timeout: defaultRequestTimeout}

type KVPair struct {
	Key   string `json:"k" yaml:"key"`
	Value string `json:"v" yaml:"value"`
}

type KVPairs []KVPair

func (kvs KVPairs) Sort() {
	sort.Slice(kvs, func(i, j int) bool {
		if kvs[i].Key != kvs[j].Key {
			return kvs[i].Key < kvs[j].Key
		}
		return kvs[i].Value < kvs[j].Value
	})
}

func (kvs KVPairs) Add(key, value string) KVPairs {
	return append(kvs, KVPair{Key: key, Value: value})
}

func cloneKVPairs(kvs KVPairs) KVPairs {
	if kvs == nil {
		return nil
	}
	out := make(KVPairs, len(kvs))
	copy(out, kvs)
	return out
}

// Remove removes the first occurrence of the key-value pair from the list.
func (kvs KVPairs) Remove(key, value string) KVPairs {
	var newKvs KVPairs
	removed := false
	for _, kv := range kvs {
		if !removed && (kv.Key == key && kv.Value == value) {
			removed = true
			continue
		}
		newKvs = append(newKvs, kv)
	}
	return newKvs
}

type Request struct {
	ID      string  `yaml:"id"`
	Name    string  `yaml:"name"`
	Method  string  `yaml:"method"`
	URL     string  `yaml:"url"`
	Body    string  `yaml:"body"` // JSON text. Older files stored a list of byte values.
	Params  KVPairs `yaml:"params,omitempty"`
	Headers KVPairs `yaml:"headers"`
	Auth    string  `yaml:"auth"`
}

// MarshalYAML writes the query into url and omits params.
// Params stays in memory as the editor cache. Older files are the only
// place that field is read.
func (r Request) MarshalYAML() (any, error) {
	type stored struct {
		ID      string  `yaml:"id"`
		Name    string  `yaml:"name"`
		Method  string  `yaml:"method"`
		URL     string  `yaml:"url"`
		Body    string  `yaml:"body"`
		Headers KVPairs `yaml:"headers"`
		Auth    string  `yaml:"auth"`
	}
	return stored{
		ID:      r.ID,
		Name:    r.Name,
		Method:  r.Method,
		URL:     r.URL,
		Body:    r.Body,
		Headers: r.Headers,
		Auth:    r.Auth,
	}, nil
}

// UnmarshalYAML accepts a string body and the legacy list of byte integers.
func (r *Request) UnmarshalYAML(node *yaml.Node) error {
	var aux struct {
		ID      string    `yaml:"id"`
		Name    string    `yaml:"name"`
		Method  string    `yaml:"method"`
		URL     string    `yaml:"url"`
		Body    yaml.Node `yaml:"body"`
		Params  KVPairs   `yaml:"params"`
		Headers KVPairs   `yaml:"headers"`
		Auth    string    `yaml:"auth"`
	}
	if err := node.Decode(&aux); err != nil {
		return err
	}
	body, err := decodeBodyNode(&aux.Body)
	if err != nil {
		return err
	}
	*r = Request{
		ID:      aux.ID,
		Name:    aux.Name,
		Method:  aux.Method,
		URL:     aux.URL,
		Body:    body,
		Params:  aux.Params,
		Headers: aux.Headers,
		Auth:    aux.Auth,
	}
	r.absorbParams()
	return nil
}

func decodeBodyNode(node *yaml.Node) (string, error) {
	if node == nil || node.Kind == 0 || node.Tag == "!!null" {
		return "", nil
	}
	switch node.Kind {
	case yaml.ScalarNode:
		return node.Value, nil
	case yaml.SequenceNode:
		var nums []int
		if err := node.Decode(&nums); err != nil {
			return "", err
		}
		buf := make([]byte, len(nums))
		for i, n := range nums {
			if n < 0 || n > 255 {
				return "", fmt.Errorf("request body byte %d out of range", n)
			}
			buf[i] = byte(n)
		}
		return string(buf), nil
	case yaml.AliasNode:
		return decodeBodyNode(node.Alias)
	default:
		return "", fmt.Errorf("request body must be a string")
	}
}

// NewRequest creates a new request with a random id.
func NewRequest(method, rawURL string) *Request {
	r := &Request{
		ID:     RandomID(),
		Method: method,
	}
	r.SetURL(rawURL)
	return r
}

func (r Request) Copy() Request {
	return Request{
		ID:      r.ID,
		Name:    r.Name,
		Method:  r.Method,
		URL:     r.URL,
		Body:    r.Body,
		Params:  cloneKVPairs(r.Params),
		Headers: cloneKVPairs(r.Headers),
		Auth:    r.Auth,
	}
}

func (r Request) CopyWithNewID() Request {
	newReq := r.Copy()
	newReq.ID = RandomID()
	return newReq
}

func (r *Request) WithName(name string) *Request {
	r.Name = name
	return r
}

func (r *Request) WithBody(body string) *Request {
	r.Body = body
	return r
}

func (r *Request) WithParam(key, value string) *Request {
	r.setQuery(append(cloneKVPairs(r.Params), KVPair{Key: key, Value: value}))
	return r
}

func (r *Request) WithParams(params KVPairs) *Request {
	r.setQuery(params)
	return r
}

func (r *Request) WithHeader(key, value string) *Request {
	r.Headers = append(r.Headers, KVPair{Key: key, Value: value})
	return r
}

func (r *Request) WithHeaders(headers KVPairs) *Request {
	r.Headers = headers
	return r
}

func (r *Request) WithAuth(auth string) *Request {
	r.Auth = auth
	return r
}

func (r Request) String() string {
	return fmt.Sprintf(
		"Request(ID=%s, Name=%s, Method=%s, URL=%s, Body=%s, Params=%v, Headers=%v, Auth=%s)",
		r.ID, r.Name, r.Method, r.URL, r.Body, r.Params, r.Headers, r.Auth,
	)
}

func (r *Request) RemoveParamI(index int) {
	if index < 0 || index >= len(r.Params) {
		return
	}
	next := cloneKVPairs(r.Params)
	next = append(next[:index], next[index+1:]...)
	r.setQuery(next)
}

func (r *Request) RemoveParam(key, value string) {
	r.setQuery(r.Params.Remove(key, value))
}

func (r *Request) UpdateParam(index int, key, value string) {
	if index < 0 || index >= len(r.Params) {
		return
	}
	next := cloneKVPairs(r.Params)
	next[index].Key = key
	next[index].Value = value
	r.setQuery(next)
}

func (r *Request) RemoveHeaderI(index int) {
	r.Headers = r.Headers[:index+copy(r.Headers[index:], r.Headers[index+1:])]
}

func (r *Request) RemoveHeader(key, value string) {
	r.Headers = r.Headers.Remove(key, value)
}

func (r *Request) UpdateHeader(index int, key, value string) {
	r.Headers[index].Key = key
	r.Headers[index].Value = value
}

// SetURL stores the URL as typed. A URL that parses replaces Params with
// its query, in order. A URL that does not parse leaves Params unchanged.
func (r *Request) SetURL(raw string) {
	r.URL = raw
	pairs, err := queryPairs(raw)
	if err != nil {
		return
	}
	r.Params = pairs
}

// absorbParams folds a legacy params list onto the URL query.
// Files written by this version omit params, so a second load does not
// append them again. The URL text is left unchanged when params is empty.
func (r *Request) absorbParams() {
	u, err := url.Parse(r.URL)
	if err != nil {
		return
	}
	pairs := parseRawQuery(u.RawQuery)
	if len(r.Params) > 0 {
		pairs = append(pairs, cloneKVPairs(r.Params)...)
		next, err := replaceRawQuery(r.URL, pairs)
		if err != nil {
			return
		}
		r.URL = next
	}
	r.Params = pairs
}

func (r *Request) setQuery(pairs KVPairs) {
	next, err := replaceRawQuery(r.URL, pairs)
	if err != nil {
		return
	}
	r.URL = next
	r.Params = cloneKVPairs(pairs)
}

func queryPairs(rawURL string) (KVPairs, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	return parseRawQuery(u.RawQuery), nil
}

func parseRawQuery(raw string) KVPairs {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "&")
	out := make(KVPairs, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		key, val, _ := strings.Cut(part, "=")
		out = append(out, KVPair{Key: queryUnescape(key), Value: queryUnescape(val)})
	}
	return out
}

func encodeQuery(pairs KVPairs) string {
	if len(pairs) == 0 {
		return ""
	}
	parts := make([]string, len(pairs))
	for i, kv := range pairs {
		parts[i] = queryEscape(kv.Key) + "=" + queryEscape(kv.Value)
	}
	return strings.Join(parts, "&")
}

// queryEscape matches QueryEscape, except a space is %20 rather than +.
func queryEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// replaceRawQuery rewrites only the query. The text before ? and the
// fragment after # stay as they were typed.
func replaceRawQuery(raw string, pairs KVPairs) (string, error) {
	if _, err := url.Parse(raw); err != nil {
		return "", err
	}
	base, frag, hasFrag := strings.Cut(raw, "#")
	if i := strings.Index(base, "?"); i >= 0 {
		base = base[:i]
	}
	if encoded := encodeQuery(pairs); encoded != "" {
		base += "?" + encoded
	}
	if hasFrag {
		base += "#" + frag
	}
	return base, nil
}

func queryUnescape(s string) string {
	v, err := url.QueryUnescape(s)
	if err != nil {
		return s
	}
	return v
}

func compactJSON(s string) (string, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(s)); err != nil {
		return "", fmt.Errorf("body is not valid json: %w", err)
	}
	return buf.String(), nil
}

// Execute sends the request and reads the response body.
// A non-2xx status is returned as a response, not an error.
// The URL is sent as stored, including its query. An empty body sends no
// body. A non-empty body must be JSON and is sent compacted. Auth, when
// set, is the Authorization header.
func (r *Request) Execute(ctx context.Context) (*Response, error) {
	return r.execute(ctx, defaultHTTPClient)
}

func (r *Request) execute(ctx context.Context, client *http.Client) (*Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if client == nil {
		client = defaultHTTPClient
	}

	var body io.Reader
	if strings.TrimSpace(r.Body) != "" {
		compact, err := compactJSON(r.Body)
		if err != nil {
			return nil, err
		}
		body = strings.NewReader(compact)
	}

	httpReq, err := http.NewRequestWithContext(ctx, r.Method, r.URL, body)
	if err != nil {
		return nil, err
	}

	for _, kv := range r.Headers {
		httpReq.Header.Add(kv.Key, kv.Value)
	}
	if body != nil && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	if r.Auth != "" {
		httpReq.Header.Set("Authorization", r.Auth)
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	headers := make(KVPairs, 0, len(resp.Header))
	for key, values := range resp.Header {
		headers = append(headers, KVPair{Key: key, Value: strings.Join(values, ", ")})
	}
	return NewResponse(resp.StatusCode, content, headers), nil
}
