package internal

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"

	"gopkg.in/yaml.v3"
)

var errAuthShape = errors.New("request auth must be a mapping")

// Kinds of credential a request can send.
// An empty kind sends nothing.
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
type Auth struct {
	Type     string `yaml:"type,omitempty"`
	Key      string `yaml:"key,omitempty"`
	Value    string `yaml:"value,omitempty"`
	In       string `yaml:"in,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	Token    string `yaml:"token,omitempty"`
}

func (a Auth) String() string {
	return a.Type
}

// MarshalYAML writes the chosen kind as a mapping.
// An empty auth is omitted by the request field.
func (a Auth) MarshalYAML() (any, error) {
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
	if a.Type == kind {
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
	}
}

// KindLabel is the name shown for the current kind.
func (a Auth) KindLabel() string {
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
// No auth adds nothing. Bearer and Basic set Authorization.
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
	}
}
