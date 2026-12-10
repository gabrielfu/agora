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

// Body kinds a request can send. An empty kind is JSON.
const (
	BodyJSON = "json"
	BodyText = "text"
	BodyXML  = "xml"
	BodyForm = "form"
)

type Request struct {
	ID       string  `yaml:"id"`
	Name     string  `yaml:"name"`
	Method   string  `yaml:"method"`
	URL      string  `yaml:"url"`
	Body     string  `yaml:"body"` // Text for JSON, text, and XML.
	BodyType string  `yaml:"body_type,omitempty"`
	Form     KVPairs `yaml:"form,omitempty"`
	Params   KVPairs `yaml:"params"`
	Headers  KVPairs `yaml:"headers"`
	Auth     Auth    `yaml:"auth,omitempty"`
}

// UnmarshalYAML reads a string body and a mapping auth.
func (r *Request) UnmarshalYAML(node *yaml.Node) error {
	var aux struct {
		ID       string    `yaml:"id"`
		Name     string    `yaml:"name"`
		Method   string    `yaml:"method"`
		URL      string    `yaml:"url"`
		Body     yaml.Node `yaml:"body"`
		BodyType string    `yaml:"body_type"`
		Form     KVPairs   `yaml:"form"`
		Params   KVPairs   `yaml:"params"`
		Headers  KVPairs   `yaml:"headers"`
		Auth     yaml.Node `yaml:"auth"`
	}
	if err := node.Decode(&aux); err != nil {
		return err
	}
	body, err := decodeBodyNode(&aux.Body)
	if err != nil {
		return err
	}
	bodyType, err := normalizeBodyType(aux.BodyType)
	if err != nil {
		return err
	}
	auth, err := decodeAuthNode(&aux.Auth)
	if err != nil {
		return err
	}
	*r = Request{
		ID:       aux.ID,
		Name:     aux.Name,
		Method:   aux.Method,
		URL:      aux.URL,
		Body:     body,
		BodyType: bodyType,
		Form:     aux.Form,
		Params:   aux.Params,
		Headers:  aux.Headers,
		Auth:     auth,
	}
	return nil
}

// normalizeBodyType stores JSON as an empty kind so older files stay unchanged.
func normalizeBodyType(raw string) (string, error) {
	switch raw {
	case "", BodyJSON:
		return "", nil
	case BodyText, BodyXML, BodyForm:
		return raw, nil
	default:
		return "", fmt.Errorf("unknown body type %q", raw)
	}
}

func decodeBodyNode(node *yaml.Node) (string, error) {
	if node == nil || node.Kind == 0 || node.Tag == "!!null" {
		return "", nil
	}
	switch node.Kind {
	case yaml.ScalarNode:
		return node.Value, nil
	case yaml.AliasNode:
		return decodeBodyNode(node.Alias)
	default:
		return "", fmt.Errorf("request body must be a string")
	}
}

// NewRequest creates a new request with a random id.
func NewRequest(method, url string) *Request {
	return &Request{
		ID:     RandomID(),
		Method: method,
		URL:    url,
	}
}

func (r Request) Copy() Request {
	return Request{
		ID:       r.ID,
		Name:     r.Name,
		Method:   r.Method,
		URL:      r.URL,
		Body:     r.Body,
		BodyType: r.BodyType,
		Form:     cloneKVPairs(r.Form),
		Params:   cloneKVPairs(r.Params),
		Headers:  cloneKVPairs(r.Headers),
		Auth:     r.Auth,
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

// EffectiveBodyType reports the kind that will be sent. An empty kind is JSON.
func (r Request) EffectiveBodyType() string {
	switch r.BodyType {
	case BodyText, BodyXML, BodyForm:
		return r.BodyType
	default:
		return BodyJSON
	}
}

// SetBodyType stores t. JSON and unknown values clear the kind.
func (r *Request) SetBodyType(t string) {
	switch t {
	case BodyText, BodyXML, BodyForm:
		r.BodyType = t
	default:
		r.BodyType = ""
	}
}

func (r *Request) WithBodyType(t string) *Request {
	r.SetBodyType(t)
	return r
}

// BodyTypeLabel is the name shown for the kind that will be sent.
func (r Request) BodyTypeLabel() string {
	switch r.EffectiveBodyType() {
	case BodyText:
		return "Text"
	case BodyXML:
		return "XML"
	case BodyForm:
		return "Form"
	default:
		return "JSON"
	}
}

// BodyTypeFromLabel maps a chooser entry to a stored kind. JSON is empty.
func BodyTypeFromLabel(label string) string {
	switch label {
	case "Text":
		return BodyText
	case "XML":
		return BodyXML
	case "Form":
		return BodyForm
	default:
		return ""
	}
}

func (r *Request) WithFormPair(key, value string) *Request {
	r.Form = append(r.Form, KVPair{Key: key, Value: value})
	return r
}

func (r *Request) UpdateForm(index int, key, value string) {
	if index < 0 || index >= len(r.Form) {
		return
	}
	r.Form[index].Key = key
	r.Form[index].Value = value
}

func (r *Request) RemoveFormI(index int) {
	if index < 0 || index >= len(r.Form) {
		return
	}
	r.Form = append(r.Form[:index], r.Form[index+1:]...)
}

func (r *Request) WithParam(key, value string) *Request {
	r.Params = append(r.Params, KVPair{Key: key, Value: value})
	return r
}

func (r *Request) WithParams(params KVPairs) *Request {
	r.Params = params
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

func (r *Request) WithAuth(auth Auth) *Request {
	r.Auth = auth
	return r
}

func (r Request) String() string {
	return fmt.Sprintf(
		"Request(ID=%s, Name=%s, Method=%s, URL=%s, BodyType=%s, Body=%s, Form=%v, Params=%v, Headers=%v, Auth=%s)",
		r.ID, r.Name, r.Method, r.URL, r.EffectiveBodyType(), r.Body, r.Form, r.Params, r.Headers, r.Auth,
	)
}

func (r *Request) RemoveParamI(index int) {
	if index < 0 || index >= len(r.Params) {
		return
	}
	r.Params = append(r.Params[:index], r.Params[index+1:]...)
}

func (r *Request) RemoveParam(key, value string) {
	r.Params = r.Params.Remove(key, value)
}

func (r *Request) UpdateParam(index int, key, value string) {
	if index < 0 || index >= len(r.Params) {
		return
	}
	r.Params[index].Key = key
	r.Params[index].Value = value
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

func compactJSON(s string) (string, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(s)); err != nil {
		return "", fmt.Errorf("body is not valid json: %w", err)
	}
	return buf.String(), nil
}

// Execute sends the request and reads the response body.
// A non-2xx status is returned as a response, not an error.
// Query pairs in the URL and in Params are both sent. The stored URL and
// Params are left unchanged. JSON is sent compacted, and a blank JSON body
// sends nothing. Text and XML are sent as stored, including spaces. Form
// pairs are sent in listed order. A Content-Type already stored on the
// request is kept. Auth is applied to the outgoing request and does not
// change the stored URL, params, headers, or body.
func (r *Request) Execute(ctx context.Context) (*Response, error) {
	return r.execute(ctx, defaultHTTPClient)
}

// requestBody is the payload and the Content-Type to use when the request
// has none. A nil reader sends no body.
func (r *Request) requestBody() (io.Reader, string, error) {
	switch r.EffectiveBodyType() {
	case BodyText:
		if r.Body == "" {
			return nil, "", nil
		}
		return strings.NewReader(r.Body), "text/plain; charset=utf-8", nil
	case BodyXML:
		if r.Body == "" {
			return nil, "", nil
		}
		return strings.NewReader(r.Body), "application/xml", nil
	case BodyForm:
		if len(r.Form) == 0 {
			return nil, "", nil
		}
		return strings.NewReader(encodeForm(r.Form)), "application/x-www-form-urlencoded", nil
	default:
		if strings.TrimSpace(r.Body) == "" {
			return nil, "", nil
		}
		compact, err := compactJSON(r.Body)
		if err != nil {
			return nil, "", err
		}
		return strings.NewReader(compact), "application/json", nil
	}
}

// encodeForm writes pairs in listed order. Spaces are plus signs, and
// duplicate keys are kept.
func encodeForm(pairs KVPairs) string {
	var b strings.Builder
	for i, kv := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(kv.Key))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(kv.Value))
	}
	return b.String()
}

func (r *Request) execute(ctx context.Context, client *http.Client) (*Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if client == nil {
		client = defaultHTTPClient
	}

	body, contentType, err := r.requestBody()
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, r.Method, r.URL, body)
	if err != nil {
		return nil, err
	}

	query := httpReq.URL.Query()
	for _, kv := range r.Params {
		query.Add(kv.Key, kv.Value)
	}

	for _, kv := range r.Headers {
		httpReq.Header.Add(kv.Key, kv.Value)
	}
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}
	r.Auth.apply(httpReq.Header, query)
	httpReq.URL.RawQuery = query.Encode()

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
