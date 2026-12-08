package internal

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"

	"gopkg.in/yaml.v3"
)

var errAuthShape = errors.New("request auth must be a string or a mapping")

// Kinds of credential a request can send.
// An empty kind sends nothing, unless Legacy is set.
const (
	AuthNone   = ""
	AuthAPIKey = "apikey"
	AuthBasic  = "basic"
	AuthBearer = "bearer"
)

// Where an API key is attached to the outgoing request.
const (
	AuthInHeader = "header"
	AuthInQuery  = "query"
)

// Auth is the credential stored on a request.
// Legacy is the raw Authorization value from an older request file.
// It is sent until a kind is chosen.
type Auth struct {
	Type     string `yaml:"type,omitempty"`
	Key      string `yaml:"key,omitempty"`
	Value    string `yaml:"value,omitempty"`
	In       string `yaml:"in,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	Token    string `yaml:"token,omitempty"`
	Legacy   string `yaml:"-"`
}

func (a Auth) String() string {
	if a.Type == AuthNone && a.Legacy != "" {
		return a.Legacy
	}
	if a.Type == AuthNone {
		return AuthNone
	}
	return a.Type
}

// MarshalYAML writes a legacy Authorization string as a scalar.
// A chosen kind is written as a mapping. An empty auth is omitted by the request field.
func (a Auth) MarshalYAML() (any, error) {
	if a.Type == AuthNone && a.Legacy != "" {
		return a.Legacy, nil
	}
	type document struct {
		Type     string `yaml:"type,omitempty"`
		Key      string `yaml:"key,omitempty"`
		Value    string `yaml:"value,omitempty"`
		In       string `yaml:"in,omitempty"`
		Username string `yaml:"username,omitempty"`
		Password string `yaml:"password,omitempty"`
		Token    string `yaml:"token,omitempty"`
	}
	doc := document{Type: a.Type}
	switch a.Type {
	case AuthAPIKey:
		doc.Key = a.Key
		doc.Value = a.Value
		doc.In = a.In
	case AuthBasic:
		doc.Username = a.Username
		doc.Password = a.Password
	case AuthBearer:
		doc.Token = a.Token
	default:
		doc.Key = a.Key
		doc.Value = a.Value
		doc.In = a.In
		doc.Username = a.Username
		doc.Password = a.Password
		doc.Token = a.Token
	}
	return doc, nil
}

func decodeAuthNode(node *yaml.Node) (Auth, error) {
	if node == nil || node.Kind == 0 || node.Tag == "!!null" {
		return Auth{}, nil
	}
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Value == "" {
			return Auth{}, nil
		}
		return Auth{Legacy: node.Value}, nil
	case yaml.MappingNode:
		var auth Auth
		if err := node.Decode(&auth); err != nil {
			return Auth{}, err
		}
		return auth, nil
	case yaml.AliasNode:
		return decodeAuthNode(node.Alias)
	default:
		return Auth{}, errAuthShape
	}
}

// SetKind selects a kind and drops fields that belong to another kind.
// Choosing the kind that is already selected keeps its fields.
func (a *Auth) SetKind(kind string) {
	if a.Legacy == "" && a.Type == kind {
		if kind == AuthAPIKey && a.In == "" {
			a.In = AuthInHeader
		}
		return
	}
	next := Auth{Type: kind}
	if kind == AuthAPIKey {
		next.In = AuthInHeader
	}
	*a = next
}

// SetField replaces one value. The kind stays as it is.
// Setting the legacy Authorization value clears any chosen kind.
func (a *Auth) SetField(id, value string) {
	switch id {
	case "key":
		a.Key = value
	case "value":
		a.Value = value
	case "username":
		a.Username = value
	case "password":
		a.Password = value
	case "token":
		a.Token = value
	case "legacy":
		*a = Auth{Legacy: value}
	}
}

// Clear removes one field. Clearing the kind removes the credential.
// Clearing where an API key is added puts it back on a header.
func (a *Auth) Clear(id string) {
	switch id {
	case "type":
		*a = Auth{}
	case "key":
		a.Key = ""
	case "value":
		a.Value = ""
	case "in":
		a.In = AuthInHeader
	case "username":
		a.Username = ""
	case "password":
		a.Password = ""
	case "token":
		a.Token = ""
	case "legacy":
		a.Legacy = ""
	}
}

// KindLabel is the name shown for the current kind.
func (a Auth) KindLabel() string {
	if a.Type == AuthNone && a.Legacy != "" {
		return "Authorization"
	}
	switch a.Type {
	case AuthAPIKey:
		return "API key"
	case AuthBasic:
		return "Basic"
	case AuthBearer:
		return "Bearer"
	case AuthNone:
		return "No auth"
	default:
		return a.Type
	}
}

// InLabel is where an API key is added.
func (a Auth) InLabel() string {
	switch a.In {
	case AuthInQuery:
		return "Query"
	case AuthInHeader, "":
		return "Header"
	default:
		return a.In
	}
}

// AuthKindFromLabel maps a type-list entry to a stored kind.
func AuthKindFromLabel(label string) (string, bool) {
	switch label {
	case "No auth":
		return AuthNone, true
	case "API key":
		return AuthAPIKey, true
	case "Basic":
		return AuthBasic, true
	case "Bearer":
		return AuthBearer, true
	default:
		return "", false
	}
}

// AuthInFromLabel maps an add-to list entry to a stored location.
func AuthInFromLabel(label string) string {
	if label == "Query" {
		return AuthInQuery
	}
	return AuthInHeader
}

// apply sets the credential on the outgoing request.
// The stored URL, params, and headers are left unchanged.
// No auth adds nothing. Bearer, Basic, and a legacy string set Authorization.
// An API key sets its header, or replaces that query key.
// An API key with an empty name adds nothing.
func (a Auth) apply(header http.Header, query url.Values) {
	switch a.Type {
	case AuthBearer:
		header.Set("Authorization", "Bearer "+a.Token)
	case AuthBasic:
		encoded := base64.StdEncoding.EncodeToString([]byte(a.Username + ":" + a.Password))
		header.Set("Authorization", "Basic "+encoded)
	case AuthAPIKey:
		if a.Key == "" {
			return
		}
		if a.In == AuthInQuery {
			query.Set(a.Key, a.Value)
			return
		}
		header.Set(a.Key, a.Value)
	default:
		if a.Legacy != "" {
			header.Set("Authorization", a.Legacy)
		}
	}
}
