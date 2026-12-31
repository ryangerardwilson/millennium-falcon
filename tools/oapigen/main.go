// Command oapigen validates openapi/openapi.yaml and generates the Go HTTP
// contract packages for both bots/c3po/site (server DTOs, route metadata,
// strict boundary validators) and internal/bots/c3po/contract (typed client
// and DTOs) so the OpenAPI document is the single source of truth (AP-2, AP-6, AP-8, TY-9).
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type specDoc struct {
	OpenAPI    string                `yaml:"openapi"`
	Info       specInfo              `yaml:"info"`
	Components specComponents        `yaml:"components"`
	Paths      map[string]specPath   `yaml:"paths"`
}

type specInfo struct {
	Title   string `yaml:"title"`
	Version string `yaml:"version"`
}

type specComponents struct {
	Schemas map[string]specSchema `yaml:"schemas"`
}

type specSchema struct {
	Type       any                   `yaml:"type"`
	Format     string                `yaml:"format"`
	Ref        string                `yaml:"$ref"`
	Required   []string              `yaml:"required"`
	Enum       []string              `yaml:"enum"`
	Properties map[string]specSchema `yaml:"properties"`
	Items      *specSchema           `yaml:"items"`
}

type specPath map[string]specOperation

type specOperation struct {
	OperationID string                  `yaml:"operationId"`
	Summary     string                  `yaml:"summary"`
	Security    *[]map[string][]string  `yaml:"security"`
	Parameters  []specParam             `yaml:"parameters"`
	RequestBody *specRequestBody        `yaml:"requestBody"`
	Responses   map[string]specResponse `yaml:"responses"`
}

type specParam struct {
	Name     string     `yaml:"name"`
	In       string     `yaml:"in"`
	Required bool       `yaml:"required"`
	Schema   specSchema `yaml:"schema"`
}

type specRequestBody struct {
	Required bool                      `yaml:"required"`
	Content  map[string]specMediaType  `yaml:"content"`
}

type specResponse struct {
	Description string                   `yaml:"description"`
	Content     map[string]specMediaType `yaml:"content"`
}

type specMediaType struct {
	Schema  specSchema `yaml:"schema"`
	Example any        `yaml:"example"`
}

type routeMeta struct {
	Method       string
	Path         string
	OperationID  string
	Public       bool
	StatusCodes  []string
}

func main() {
	specPath := flag.String("spec", "openapi/openapi.yaml", "path to openapi.yaml")
	clientOut := flag.String("client", "", "output path for generated client contract")
	serverOut := flag.String("server", "", "output path for generated server contract")
	checkOnly := flag.Bool("check", false, "validate spec and check generated files are up to date")
	flag.Parse()

	raw, err := os.ReadFile(*specPath)
	if err != nil {
		fatal(err)
	}
	var doc specDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		fatal(fmt.Errorf("parse %s: %w", *specPath, err))
	}
	routes, err := validateSpec(doc)
	if err != nil {
		fatal(fmt.Errorf("validate %s: %w", *specPath, err))
	}

	if *serverOut != "" {
		src, err := generateServer(doc, routes)
		if err != nil {
			fatal(err)
		}
		if err := writeOrCheck(*serverOut, src, *checkOnly); err != nil {
			fatal(err)
		}
	}
	if *clientOut != "" {
		src, err := generateClient(doc, routes)
		if err != nil {
			fatal(err)
		}
		if err := writeOrCheck(*clientOut, src, *checkOnly); err != nil {
			fatal(err)
		}
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "oapigen: %v\n", err)
	os.Exit(1)
}

func writeOrCheck(path string, want []byte, checkOnly bool) error {
	if checkOnly {
		got, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("missing generated file %s: %w", path, err)
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("generated file %s is out of date; run go generate ./internal/bots/c3po/contract", path)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, want, 0o644)
}

func validateSpec(doc specDoc) ([]routeMeta, error) {
	if !strings.HasPrefix(doc.OpenAPI, "3.1") {
		return nil, fmt.Errorf("expected OpenAPI 3.1.x, got %q", doc.OpenAPI)
	}
	if _, ok := doc.Components.Schemas["Error"]; !ok {
		return nil, errors.New("components.schemas.Error is required (AP-5)")
	}
	seenIDs := map[string]bool{}
	var paths []string
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var routes []routeMeta
	for _, p := range paths {
		ops := doc.Paths[p]
		var methods []string
		for m := range ops {
			methods = append(methods, m)
		}
		sort.Strings(methods)
		for _, m := range methods {
			op := ops[m]
			if err := validateOperation(doc, strings.ToUpper(m), p, op, seenIDs); err != nil {
				return nil, err
			}
			var codes []string
			for code := range op.Responses {
				codes = append(codes, code)
			}
			sort.Strings(codes)
			public := op.Security != nil && len(*op.Security) == 0
			routes = append(routes, routeMeta{
				Method:      strings.ToUpper(m),
				Path:        p,
				OperationID: op.OperationID,
				Public:      public,
				StatusCodes: codes,
			})
		}
	}
	return routes, nil
}

func validateOperation(doc specDoc, method, path string, op specOperation, seenIDs map[string]bool) error {
	if strings.TrimSpace(op.OperationID) == "" {
		return fmt.Errorf("%s %s: missing operationId (AP-12)", method, path)
	}
	if seenIDs[op.OperationID] {
		return fmt.Errorf("%s %s: duplicate operationId %q (AP-12)", method, path, op.OperationID)
	}
	seenIDs[op.OperationID] = true
	if len(op.Responses) == 0 {
		return fmt.Errorf("%s %s: no responses declared (AP-3)", method, path)
	}
	hasExample := false
	for code, resp := range op.Responses {
		if err := validateResponse(doc, method, path, code, resp, &hasExample); err != nil {
			return err
		}
	}
	if op.RequestBody != nil {
		for _, mt := range op.RequestBody.Content {
			if mt.Example != nil {
				hasExample = true
			}
			if err := checkRef(doc, mt.Schema); err != nil {
				return fmt.Errorf("%s %s requestBody: %w", method, path, err)
			}
		}
	}
	if !hasExample {
		return fmt.Errorf("%s %s (%s): missing example (AP-12)", method, path, op.OperationID)
	}
	return nil
}

func validateResponse(doc specDoc, method, path, code string, resp specResponse, hasExample *bool) error {
	if code == "204" {
		*hasExample = true
		return nil
	}
	if len(resp.Content) == 0 {
		return fmt.Errorf("%s %s status %s: response missing content schema (AP-3)", method, path, code)
	}
	for ctype, mt := range resp.Content {
		if mt.Example != nil {
			*hasExample = true
		}
		if err := checkRef(doc, mt.Schema); err != nil {
			return fmt.Errorf("%s %s status %s (%s): %w", method, path, code, ctype, err)
		}
		if (strings.HasPrefix(code, "4") || strings.HasPrefix(code, "5")) && mt.Schema.Ref != "#/components/schemas/Error" {
			return fmt.Errorf("%s %s status %s: error response must $ref #/components/schemas/Error (AP-5)", method, path, code)
		}
	}
	return nil
}

func checkRef(doc specDoc, s specSchema) error {
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		if _, ok := doc.Components.Schemas[name]; !ok {
			return fmt.Errorf("unresolved $ref %q", s.Ref)
		}
	}
	if s.Items != nil {
		return checkRef(doc, *s.Items)
	}
	return nil
}

func writeSchemas(buf *bytes.Buffer, doc specDoc) {
	var names []string
	for name := range doc.Components.Schemas {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		s := doc.Components.Schemas[name]
		required := map[string]bool{}
		for _, r := range s.Required {
			required[r] = true
		}
		fmt.Fprintf(buf, "\n// %s is generated from #/components/schemas/%s.\n", name, name)
		fmt.Fprintf(buf, "type %s struct {\n", name)
		var propNames []string
		for pn := range s.Properties {
			propNames = append(propNames, pn)
		}
		sort.Strings(propNames)
		for _, pn := range propNames {
			prop := s.Properties[pn]
			goField := toCamel(pn)
			goType := schemaGoType(prop)
			tag := pn
			if !required[pn] && goType != "bool" && !strings.HasPrefix(goType, "[]") {
				tag += ",omitempty"
			}
			fmt.Fprintf(buf, "\t%s %s `json:%q`\n", goField, goType, tag)
		}
		fmt.Fprintf(buf, "}\n")
	}
}

func schemaGoType(s specSchema) string {
	if s.Ref != "" {
		return strings.TrimPrefix(s.Ref, "#/components/schemas/")
	}
	nullable := false
	baseType := ""
	switch t := s.Type.(type) {
	case string:
		baseType = t
	case []any:
		for _, item := range t {
			str := fmt.Sprint(item)
			if str == "null" {
				nullable = true
			} else {
				baseType = str
			}
		}
	}
	switch baseType {
	case "integer":
		if s.Format == "int64" {
			return "int64"
		}
		return "int"
	case "boolean":
		return "bool"
	case "array":
		if s.Items != nil {
			return "[]" + schemaGoType(*s.Items)
		}
		return "[]string"
	case "string":
		if s.Format == "date-time" {
			if nullable {
				return "*time.Time"
			}
			return "time.Time"
		}
		return "string"
	default:
		return "string"
	}
}

func toCamel(snake string) string {
	acronyms := map[string]string{"id": "ID", "url": "URL", "api": "API", "json": "JSON"}
	parts := strings.Split(snake, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if ac, ok := acronyms[strings.ToLower(p)]; ok {
			b.WriteString(ac)
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}

func generateServer(doc specDoc, routes []routeMeta) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(`// Code generated by tools/oapigen from openapi/openapi.yaml; DO NOT EDIT.

package contract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const OpenAPIVersion = ` + fmt.Sprintf("%q", doc.Info.Version) + `

// RouteSpec describes one OpenAPI operation for runtime and test conformance.
type RouteSpec struct {
	Method      string
	Path        string
	OperationID string
	Public      bool
	StatusCodes []string
}

// Routes lists every operation declared in openapi/openapi.yaml.
var Routes = []RouteSpec{
`)
	for _, r := range routes {
		fmt.Fprintf(&buf, "\t{Method: %q, Path: %q, OperationID: %q, Public: %v, StatusCodes: %#v},\n",
			r.Method, r.Path, r.OperationID, r.Public, r.StatusCodes)
	}
	buf.WriteString("}\n")
	writeSchemas(&buf, doc)

	buf.WriteString(`
var (
	dateKeyRe = regexp.MustCompile(` + "`^\\d{4}-\\d{2}-\\d{2}$`" + `)
	slugRe    = regexp.MustCompile(` + "`^[a-z0-9]+(?:-[a-z0-9]+)*$`" + `)
)

// WriteJSON encodes v as JSON with status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError emits the canonical OpenAPI Error payload (AP-5).
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, Error{Error: message})
}

// WriteNoContent writes HTTP 204 with an empty body.
func WriteNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// DecodeStrictJSON decodes up to 2 MiB of JSON while rejecting unknown fields (AP-4).
func DecodeStrictJSON(r *http.Request, dst any) error {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		return errors.New("could not read request body")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON value")
	}
	return nil
}

// ValidateReleaseStatusQuery enforces the OpenAPI enum on ?status (AP-4).
func ValidateReleaseStatusQuery(raw string) (string, error) {
	s := strings.TrimSpace(strings.ToLower(raw))
	switch s {
	case "", "draft", "published":
		return s, nil
	default:
		return "", fmt.Errorf("invalid status query %q (want draft or published)", raw)
	}
}

// ParsePagination parses optional limit/offset query parameters safely (AP-10, DA-9).
func ParsePagination(r *http.Request, defaultLimit, maxLimit int) (limit, offset int, err error) {
	limit = defaultLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil || v < 1 || v > maxLimit {
			return 0, 0, fmt.Errorf("limit must be an integer between 1 and %d", maxLimit)
		}
		limit = v
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("offset")); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil || v < 0 {
			return 0, 0, errors.New("offset must be a non-negative integer")
		}
		offset = v
	}
	return limit, offset, nil
}

// ValidateReleaseInput enforces OpenAPI Release constraints at the HTTP boundary (AP-4).
func ValidateReleaseInput(in Release) error {
	if strings.TrimSpace(in.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(in.Body) == "" {
		return errors.New("body is required")
	}
	dk := strings.TrimSpace(in.DateKey)
	if dk == "" || !dateKeyRe.MatchString(dk) {
		return errors.New("date_key must match YYYY-MM-DD")
	}
	if in.Slug != "" && (len(in.Slug) < 2 || len(in.Slug) > 120 || !slugRe.MatchString(strings.TrimSpace(in.Slug))) {
		return errors.New("slug must be lowercase letters, numbers, and hyphens")
	}
	if in.Minutes != 0 && (in.Minutes < 1 || in.Minutes > 119) {
		return errors.New("minutes must be between 1 and 119")
	}
	switch strings.ToLower(strings.TrimSpace(in.Status)) {
	case "", "draft", "published":
		return nil
	default:
		return fmt.Errorf("invalid status %q (want draft or published)", in.Status)
	}
}

// ValidatePageInput enforces OpenAPI Page constraints at the HTTP boundary (AP-4).
func ValidatePageInput(slug string, in Page) error {
	s := strings.TrimSpace(slug)
	if s == "home" || len(s) < 2 || len(s) > 120 || !slugRe.MatchString(s) {
		return errors.New("page slug is not valid")
	}
	if strings.TrimSpace(in.Title) == "" {
		return errors.New("page title is required")
	}
	if strings.TrimSpace(in.Body) == "" {
		return errors.New("page body is required")
	}
	return nil
}

// ValidateCreateKey enforces OpenAPI CreateKeyRequest constraints at the boundary (AP-4).
func ValidateCreateKey(in CreateKeyRequest) error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("name is required")
	}
	return nil
}
`)
	return format.Source(buf.Bytes())
}

func generateClient(doc specDoc, _ []routeMeta) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(`// Code generated by tools/oapigen from openapi/openapi.yaml; DO NOT EDIT.

package contract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const OpenAPIVersion = ` + fmt.Sprintf("%q", doc.Info.Version) + `
`)
	writeSchemas(&buf, doc)

	buf.WriteString(`
// APIError represents an HTTP error returned by the ryangerardwilson.com API.
type APIError struct {
	Status int
	Detail string
}

func (e *APIError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("the site returned %d", e.Status)
	}
	return e.Detail
}

// Client is the OpenAPI-generated HTTP client for ryangerardwilson.com (AP-8).
// The bearer token is never logged.
type Client struct {
	Origin string
	Token  string
	HTTP   *http.Client
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func (c *Client) ListReleases() ([]Release, error) {
	var out []Release
	err := c.do(http.MethodGet, "/api/v1/releases", nil, &out)
	return out, err
}

func (c *Client) GetRelease(slug string) (Release, error) {
	var out Release
	err := c.do(http.MethodGet, "/api/v1/releases/"+slug, nil, &out)
	return out, err
}

func (c *Client) CreateRelease(in Release) (Release, error) {
	var out Release
	err := c.do(http.MethodPost, "/api/v1/releases", in, &out)
	return out, err
}

func (c *Client) UpdateRelease(slug string, in Release) (Release, error) {
	var out Release
	err := c.do(http.MethodPut, "/api/v1/releases/"+slug, in, &out)
	return out, err
}

func (c *Client) DeleteRelease(slug string) error {
	return c.do(http.MethodDelete, "/api/v1/releases/"+slug, nil, nil)
}

func (c *Client) GetLanding() (Landing, error) {
	var out Landing
	err := c.do(http.MethodGet, "/api/v1/landing", nil, &out)
	return out, err
}

func (c *Client) PutLanding(in Landing) (Landing, error) {
	if in.Socials == nil {
		in.Socials = []Social{}
	}
	if in.Crew == nil {
		in.Crew = []CrewMember{}
	}
	var out Landing
	err := c.do(http.MethodPut, "/api/v1/landing", in, &out)
	return out, err
}

func (c *Client) PutMedia(name string, raw []byte) (Landing, error) {
	var out Landing
	err := c.doRaw(http.MethodPut, "/api/v1/media/"+name, "application/octet-stream", raw, &out)
	return out, err
}

func (c *Client) ListPages() ([]Page, error) {
	var out []Page
	err := c.do(http.MethodGet, "/api/v1/pages", nil, &out)
	return out, err
}

func (c *Client) GetPage(slug string) (Page, error) {
	var out Page
	err := c.do(http.MethodGet, "/api/v1/pages/"+slug, nil, &out)
	return out, err
}

func (c *Client) PutPage(slug string, in Page) (Page, error) {
	var out Page
	err := c.do(http.MethodPut, "/api/v1/pages/"+slug, in, &out)
	return out, err
}

func (c *Client) DeletePage(slug string) error {
	return c.do(http.MethodDelete, "/api/v1/pages/"+slug, nil, nil)
}

func (c *Client) ListKeys() ([]Key, error) {
	var out []Key
	err := c.do(http.MethodGet, "/api/v1/keys", nil, &out)
	return out, err
}

func (c *Client) CreateKey(name string) (Key, error) {
	var out Key
	err := c.do(http.MethodPost, "/api/v1/keys", CreateKeyRequest{Name: name}, &out)
	return out, err
}

func (c *Client) DeleteKey(id int64) error {
	return c.do(http.MethodDelete, fmt.Sprintf("/api/v1/keys/%d", id), nil, nil)
}

func (c *Client) do(method, path string, in, out any) error {
	var body []byte
	var err error
	if in != nil {
		body, err = json.Marshal(in)
		if err != nil {
			return err
		}
	}
	return c.doRaw(method, path, "application/json", body, out)
}

func (c *Client) doRaw(method, path, contentType string, body []byte, out any) error {
	origin := strings.TrimRight(strings.TrimSpace(c.Origin), "/")
	if origin == "" {
		return errors.New("c3po origin is empty")
	}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, origin+path, reader)
	if err != nil {
		return err
	}
	if strings.TrimSpace(c.Token) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.Token))
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr Error
		_ = json.Unmarshal(raw, &apiErr)
		return &APIError{Status: resp.StatusCode, Detail: strings.TrimSpace(apiErr.Error)}
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}
`)
	return format.Source(buf.Bytes())
}
