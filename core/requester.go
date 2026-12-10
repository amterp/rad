package core

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/amterp/rad/rts/rl"
)

var (
	statusOk     = 200
	emptyHeaders = make(map[string][]string)
)

type Requester struct {
	insecure       bool
	insecureClient *http.Client // cached; created lazily to reuse http.Transport connection pool
	// Ordered so that when several patterns match a URL, the first one given wins.
	mockedResponses []mockedResponse
	captureRequest  func(HttpRequest)
}

type mockedResponse struct {
	urlRegex *regexp.Regexp
	jsonPath string
}

type RequestDef struct {
	Method   string
	Url      string
	Headers  map[string][]string
	Body     *string
	Insecure bool
	Quiet    bool
	Timeout  time.Duration // zero means no timeout
}

func NewRequestDef(method, url string, headers map[string][]string, body *string) RequestDef {
	return RequestDef{
		Method:  method,
		Url:     url,
		Headers: headers,
		Body:    body,
	}
}

func (r RequestDef) BodyReader() io.Reader {
	if r.Body == nil {
		return strings.NewReader("") // todo same as nil?
	}
	return strings.NewReader(*r.Body)
}

// todo we should add more e.g. reason, message
type ResponseDef struct {
	Success         bool // true if 2xx response, else false
	StatusCode      *int
	Headers         *map[string][]string
	Body            *string
	Error           *string // signifies error making request
	DurationSeconds float64
}

func NewResponseDef(
	statusCode *int,
	headers *map[string][]string,
	body *string,
	error *string,
	durationSeconds float64,
) ResponseDef {
	success := false
	if statusCode != nil && *statusCode >= 200 && *statusCode < 300 {
		success = true
	}

	return ResponseDef{
		Success:         success,
		StatusCode:      statusCode,
		Headers:         headers,
		Body:            body,
		Error:           error,
		DurationSeconds: durationSeconds,
	}
}

type HttpRequest struct {
	RequestDef  RequestDef
	ResponseDef ResponseDef
}

func (r ResponseDef) ToRadMap(i *Interpreter, callNode rl.Node) *RadMap {
	radMap := NewRadMap()

	radMap.SetPrimitiveBool("success", r.Success)
	if r.StatusCode != nil {
		radMap.SetPrimitiveInt("status_code", *r.StatusCode)
	}
	headers := NewRadMap()
	if r.Headers != nil {
		for key, values := range *r.Headers {
			headers.Set(newRadValue(i, callNode, key), newRadValue(i, callNode, values))
		}
	}
	radMap.Set(newRadValue(i, callNode, "headers"), newRadValue(i, callNode, headers))
	if r.Body != nil {
		out, _ := TryConvertJsonToNativeTypes(i, callNode, *r.Body)
		radMap.Set(newRadValue(i, callNode, "body"), out)
	}
	if r.Error != nil {
		radMap.SetPrimitiveStr("error", *r.Error)
	}
	radMap.SetPrimitiveFloat("duration_seconds", r.DurationSeconds)

	return radMap
}

func NewRequester() *Requester {
	return &Requester{}
}

func (r *Requester) SetInsecure(insecure bool) {
	r.insecure = insecure
}

func (r *Requester) IsInsecure() bool {
	return r.insecure
}

func (r *Requester) getClient(insecureOverride bool) *http.Client {
	if r.insecure || insecureOverride {
		if r.insecureClient == nil {
			r.insecureClient = &http.Client{
				Transport: &http.Transport{
					TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // #nosec G402 - intentional user-requested TLS bypass
				},
			}
		}
		return r.insecureClient
	}
	return http.DefaultClient
}

func (r *Requester) AddMockedResponse(urlRegex string, jsonPath string) error {
	re, err := regexp.Compile(urlRegex)
	if err != nil {
		return err
	}
	r.mockedResponses = append(r.mockedResponses, mockedResponse{urlRegex: re, jsonPath: jsonPath})
	return nil
}

func (r *Requester) ClearMockedResponses() {
	r.mockedResponses = nil
}

func (r *Requester) SetCaptureCallback(cb func(HttpRequest)) {
	r.captureRequest = cb
}

// Request executes an HTTP request. ctx is the signal-cancellation context;
// if it fires (e.g. SIGINT), the in-flight request is aborted. Tests can pass
// context.Background() if signal handling is not relevant.
func (r *Requester) Request(ctx context.Context, def RequestDef) ResponseDef {
	signalCtx := ctx
	if def.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, def.Timeout)
		defer cancel()
	}

	sanitizedURL, err := sanitizeUrlString(def.Url)
	if err != nil {
		msg := fmt.Sprintf("Failed to create HTTP request: %v", err)
		return NewResponseDef(nil, nil, nil, &msg, 0)
	}

	// Create request with sanitized URL. Using ctx so a signal interrupts the
	// blocking I/O of client.Do() below.
	req, err := http.NewRequestWithContext(ctx, def.Method, sanitizedURL, def.BodyReader())
	if err != nil {
		msg := fmt.Sprintf("Failed to create HTTP request: %v", err)
		return NewResponseDef(nil, nil, nil, &msg, 0)
	}

	// Apply headers after successful request creation
	for key, values := range def.Headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	response := r.request(req, def.Insecure, def.Quiet)
	if response.Error != nil && ctx.Err() == context.DeadlineExceeded && signalCtx.Err() == nil {
		msg := fmt.Sprintf("Request timed out after %s", def.Timeout)
		response.Error = &msg
	}

	if r.captureRequest != nil {
		// Capture what was actually sent (with sanitized URL)
		actualDef := RequestDef{
			Method:   def.Method,
			Url:      req.URL.String(), // Use the actual sanitized URL sent
			Headers:  def.Headers,
			Body:     def.Body,
			Insecure: def.Insecure,
			Timeout:  def.Timeout,
		}
		r.captureRequest(HttpRequest{
			RequestDef:  actualDef,
			ResponseDef: response,
		})
	}

	return response
}

func (r *Requester) RequestJson(ctx context.Context, url string, insecure bool, quiet bool) (interface{}, error) {
	reqDef := NewRequestDef("GET", url, emptyHeaders, nil)
	reqDef.Insecure = insecure
	reqDef.Quiet = quiet
	response := r.Request(ctx, reqDef)

	if !response.Success {
		if response.Error != nil {
			return nil, fmt.Errorf("request failed: %s", *response.Error)
		} else if response.StatusCode != nil {
			return nil, fmt.Errorf("request failed: non-successful status code %d", *response.StatusCode)
		} else {
			return nil, fmt.Errorf("request failed: unknown reason") // this probably signifies a bug in Rad
		}
	}

	body := *response.Body
	bodyBytes := []byte(body)
	isValidJson := json.Valid(bodyBytes)
	if !isValidJson {
		preview := body
		if len(preview) > 50 {
			preview = preview[:50]
		}
		return nil, fmt.Errorf("received invalid JSON in response (truncated max 50 chars): [%s]", preview)
	}

	// UseNumber keeps ints above 2^53 exact, matching http_* and parse_json.
	var data interface{}
	decoder := json.NewDecoder(bytes.NewReader(bodyBytes))
	decoder.UseNumber()
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %w", err)
	}
	return data, nil
}

func (r *Requester) request(req *http.Request, insecureOverride bool, quiet bool) ResponseDef {
	mockJson, ok := r.resolveMockedResponse(req.URL.String())
	if ok {
		return NewResponseDef(&statusOk, &emptyHeaders, &mockJson, nil, 0)
	}

	if !quiet {
		RP.RadStderrf("Querying url: %s\n", req.URL.String())
	}
	start := RClock.Now()
	client := r.getClient(insecureOverride)
	resp, err := client.Do(req)
	durationSeconds := RClock.Now().Sub(start).Seconds()

	if err != nil {
		msg := fmt.Sprintf("Failed to make HTTP request: %v", err)
		return NewResponseDef(nil, nil, nil, &msg, durationSeconds)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		msg := fmt.Sprintf("Failed to read response body: %v", err)
		return NewResponseDef(nil, nil, nil, &msg, durationSeconds)
	}
	bodyStr := string(body)
	headers := map[string][]string(resp.Header)

	return NewResponseDef(&resp.StatusCode, &headers, &bodyStr, nil, durationSeconds)
}

// appendQueryParams adds params to rawUrl's query string, after any query it
// already has and before any fragment. Keys and values are encoded here, so a
// value containing & or = stays one parameter; sanitizeUrlString later decodes
// and re-encodes each pair to the same text.
func appendQueryParams(rawUrl string, params [][2]string) string {
	if len(params) == 0 {
		return rawUrl
	}
	base, fragment, hasFragment := strings.Cut(rawUrl, "#")

	pairs := make([]string, len(params))
	for i, p := range params {
		pairs[i] = safeQueryEscape(p[0]) + "=" + safeQueryEscape(p[1])
	}

	sep := "&"
	if !strings.Contains(base, "?") {
		sep = "?"
	} else if strings.HasSuffix(base, "?") || strings.HasSuffix(base, "&") {
		sep = ""
	}

	result := base + sep + strings.Join(pairs, "&")
	if hasFragment {
		result += "#" + fragment
	}
	return result
}

// safeQueryEscape encodes for query components using %20 for spaces.
// This eliminates ambiguity: literal '+' becomes %2B, space becomes %20.
func safeQueryEscape(s string) string {
	// url.QueryEscape: escapes '+' as %2B and ' ' as '+'
	// We normalize '+' (spaces) to %20 for clarity and consistency with path encoding.
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// sanitizeUrlString normalizes URL encoding while preserving user intent.
// Path: percent-encodes per RFC 3986 (spaces→%20, unicode→percent-encoded)
// Query: percent-encodes with %20 for spaces (not +), preserves parameter order
// Idempotent: handles partially-encoded URLs by decoding then re-encoding.
func sanitizeUrlString(rawUrl string) (string, error) {
	u, err := url.Parse(rawUrl)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	if q := u.RawQuery; q != "" {
		// Parse manually to preserve parameter order (url.ParseQuery returns map, loses order)
		parts := strings.Split(q, "&")
		out := make([]string, 0, len(parts))

		for _, p := range parts {
			if p == "" {
				// Skip empty segments like trailing '&'
				continue
			}
			kv := strings.SplitN(p, "=", 2)

			// Decode %XX but DO NOT treat '+' as space (use PathUnescape, not QueryUnescape)
			key, err := url.PathUnescape(kv[0])
			if err != nil {
				return "", fmt.Errorf("invalid percent-encoding in query key %q: %w", kv[0], err)
			}

			if len(kv) == 1 {
				// Flag-style param with no '=' (e.g., ?debug)
				out = append(out, safeQueryEscape(key))
				continue
			}

			val, err := url.PathUnescape(kv[1])
			if err != nil {
				return "", fmt.Errorf("invalid percent-encoding in query value for key %q: %w", key, err)
			}

			out = append(out, safeQueryEscape(key)+"="+safeQueryEscape(val))
		}
		u.RawQuery = strings.Join(out, "&")
	}

	// u.String() automatically percent-encodes the path per RFC 3986
	return u.String(), nil
}

func (r *Requester) resolveMockedResponse(url string) (string, bool) {
	for _, mock := range r.mockedResponses {
		if mock.urlRegex.MatchString(url) {
			RP.RadStderrf("Mocking response for url (matched %q): %s\n", mock.urlRegex.String(), url)
			return r.loadMockedResponse(mock.jsonPath), true
		}
		RP.RadDebugf("No match for url %q against regex %q", url, mock.urlRegex.String())
	}
	return "", false
}

func (r *Requester) loadMockedResponse(path string) string {
	file, err := os.Open(path)
	if err != nil {
		RP.ErrorExit(fmt.Sprintf("Error opening file %s: %v\n", path, err))
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		RP.ErrorExit(fmt.Sprintf("Error reading file %s: %v\n", path, err))
	}
	return string(data)
}
