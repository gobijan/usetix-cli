package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxResponseSize = 10 << 20

type Client struct {
	baseURL    *url.URL
	token      string
	httpClient *http.Client
	userAgent  string

	mu      sync.Mutex
	account *accountInfo
}

type Option func(*Client)

func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		if httpClient != nil {
			client.httpClient = httpClient
		}
	}
}

func New(baseURL, token, version string, options ...Option) (*Client, error) {
	parsedURL, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, fmt.Errorf("parse API URL: %w", err)
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, errors.New("API URL must use http or https")
	}
	if parsedURL.Host == "" {
		return nil, errors.New("API URL must include a host")
	}

	client := &Client{
		baseURL: parsedURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		userAgent: "usetix-cli/" + version,
	}
	for _, option := range options {
		option(client)
	}

	return client, nil
}

type APIError struct {
	StatusCode int
	Name       string
	Message    string
	Body       string
	Errors     map[string][]string
	RetryAfter int
}

type APIResponse struct {
	Data        any
	StatusCode  int
	Location    string
	ETag        string
	Link        string
	ContentType string
}

func (err *APIError) Error() string {
	if message := err.validationMessage(); message != "" {
		return message
	}
	if err.Message != "" {
		return err.Message
	}
	if err.Body == "" {
		return fmt.Sprintf("Usetix API returned %s", http.StatusText(err.StatusCode))
	}
	return fmt.Sprintf("Usetix API returned %s: %s", http.StatusText(err.StatusCode), err.Body)
}

// validationMessage flattens the server's {"errors": {"field": ["…"]}} map
// into "field: message" lines so validation failures read naturally.
func (err *APIError) validationMessage() string {
	if len(err.Errors) == 0 {
		return ""
	}
	fields := make([]string, 0, len(err.Errors))
	for field := range err.Errors {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	lines := make([]string, 0, len(fields))
	for _, field := range fields {
		for _, message := range err.Errors[field] {
			if field == "base" {
				lines = append(lines, message)
			} else {
				lines = append(lines, field+": "+message)
			}
		}
	}
	return strings.Join(lines, "; ")
}

func (client *Client) Check(ctx context.Context) error {
	_, err := client.accountInfo(ctx)
	return err
}

func (client *Client) AccountID(ctx context.Context) (string, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return "", err
	}
	return info.ID, nil
}

func (client *Client) Request(ctx context.Context, method, path string, body any) (APIResponse, error) {
	var data any
	response, err := client.do(ctx, method, path, body, &data)
	if err != nil {
		return APIResponse{}, err
	}
	response.Data = data
	return response, nil
}

// Download streams a response body to destination without JSON decoding,
// for CSV, XLSX, PDF, and other non-JSON exports.
func (client *Client) Download(ctx context.Context, method, path string, destination io.Writer) (APIResponse, int64, error) {
	request, err := client.newRequest(ctx, method, path, nil, nil)
	if err != nil {
		return APIResponse{}, 0, err
	}
	request.Header.Set("Accept", "*/*")

	response, err := client.httpClient.Do(request)
	if err != nil {
		return APIResponse{}, 0, fmt.Errorf("request Usetix API: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return APIResponse{}, 0, client.translateAPIError(method, readAPIError(response))
	}

	written, err := io.Copy(destination, response.Body)
	if err != nil {
		return APIResponse{}, written, fmt.Errorf("download response body: %w", err)
	}
	return apiResponseFrom(response), written, nil
}

// UnexpectedContentError reports an export that answered with something
// other than the requested media type, such as a sign-in page after a
// redirect. RedirectedTo is the path the request ended at, if it moved.
type UnexpectedContentError struct {
	Want         string
	Got          string
	RedirectedTo string
}

func (err *UnexpectedContentError) Error() string {
	got := err.Got
	if got == "" {
		got = "no content type"
	}
	message := fmt.Sprintf("Usetix answered with %s instead of %s", got, err.Want)
	if err.RedirectedTo != "" {
		message += " after redirecting to " + err.RedirectedTo
	}
	return message
}

// Export streams a non-JSON export such as CSV to the writer open returns. It
// asks for mediaType and refuses any other answer before open is called, so
// a page the server turned the request away to never ends up in the file.
func (client *Client) Export(ctx context.Context, path, mediaType string, open func() (io.Writer, error)) (APIResponse, int64, error) {
	request, err := client.newRequest(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return APIResponse{}, 0, err
	}
	request.Header.Set("Accept", mediaType)

	response, err := client.httpClient.Do(request)
	if err != nil {
		return APIResponse{}, 0, fmt.Errorf("request Usetix API: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return APIResponse{}, 0, client.translateAPIError(http.MethodGet, readAPIError(response))
	}
	if got, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type")); got != mediaType {
		unexpected := &UnexpectedContentError{Want: mediaType, Got: got}
		if final := response.Request; final != nil && final.URL.Path != request.URL.Path {
			unexpected.RedirectedTo = final.URL.Path
		}
		return APIResponse{}, 0, unexpected
	}

	destination, err := open()
	if err != nil {
		return APIResponse{}, 0, err
	}
	written, err := io.Copy(destination, response.Body)
	if err != nil {
		return APIResponse{}, written, fmt.Errorf("download response body: %w", err)
	}
	return apiResponseFrom(response), written, nil
}

func (client *Client) get(ctx context.Context, path string, destination any) error {
	_, err := client.do(ctx, http.MethodGet, path, nil, destination)
	return err
}

func (client *Client) post(ctx context.Context, path string, body, destination any) (APIResponse, error) {
	return client.do(ctx, http.MethodPost, path, body, destination)
}

func (client *Client) postWithHeaders(ctx context.Context, path string, headers map[string]string, body, destination any) (APIResponse, error) {
	return client.doWithHeaders(ctx, http.MethodPost, path, headers, body, destination)
}

func (client *Client) postRaw(ctx context.Context, path string, contentType string, headers map[string]string, rawBody []byte, destination any) (APIResponse, error) {
	endpoint, err := client.endpoint(path)
	if err != nil {
		return APIResponse{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(rawBody))
	if err != nil {
		return APIResponse{}, fmt.Errorf("create API request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if client.token != "" {
		request.Header.Set("Authorization", "Bearer "+client.token)
	}
	request.Header.Set("User-Agent", client.userAgent)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		if v != "" {
			request.Header.Set(k, v)
		}
	}
	return client.executeRequest(request, http.MethodPost, destination)
}

func (client *Client) patch(ctx context.Context, path string, body, destination any) error {
	_, err := client.do(ctx, http.MethodPatch, path, body, destination)
	return err
}

func (client *Client) put(ctx context.Context, path string, body, destination any) error {
	_, err := client.do(ctx, http.MethodPut, path, body, destination)
	return err
}

func (client *Client) delete(ctx context.Context, path string, destination any) error {
	_, err := client.do(ctx, http.MethodDelete, path, nil, destination)
	return err
}

func (client *Client) do(ctx context.Context, method, path string, body, destination any) (APIResponse, error) {
	return client.doWithHeaders(ctx, method, path, nil, body, destination)
}

func (client *Client) doWithHeaders(ctx context.Context, method, path string, headers map[string]string, body, destination any) (APIResponse, error) {
	request, err := client.newRequest(ctx, method, path, headers, body)
	if err != nil {
		return APIResponse{}, err
	}
	return client.executeRequest(request, method, destination)
}

func (client *Client) executeRequest(request *http.Request, method string, destination any) (APIResponse, error) {
	response, err := client.httpClient.Do(request)
	if err != nil {
		return APIResponse{}, fmt.Errorf("request Usetix API: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return APIResponse{}, client.translateAPIError(method, readAPIError(response))
	}

	result := apiResponseFrom(response)
	if destination == nil || response.StatusCode == http.StatusNoContent || method == http.MethodHead {
		return result, nil
	}

	limited := io.LimitReader(response.Body, maxResponseSize+1)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return APIResponse{}, fmt.Errorf("read Usetix API response: %w", err)
	}
	if len(payload) > maxResponseSize {
		return APIResponse{}, fmt.Errorf("Usetix API response exceeds the %d MiB limit", maxResponseSize>>20)
	}
	if len(bytes.TrimSpace(payload)) == 0 {
		return result, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	if err := decoder.Decode(destination); err != nil && !errors.Is(err, io.EOF) {
		return APIResponse{}, fmt.Errorf("decode Usetix API response: %w", err)
	}
	return result, nil
}

func (client *Client) newRequest(ctx context.Context, method, path string, headers map[string]string, body any) (*http.Request, error) {
	endpoint, err := client.endpoint(path)
	if err != nil {
		return nil, err
	}

	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode API request: %w", err)
		}
		requestBody = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), requestBody)
	if err != nil {
		return nil, fmt.Errorf("create API request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if client.token != "" {
		request.Header.Set("Authorization", "Bearer "+client.token)
	}
	request.Header.Set("User-Agent", client.userAgent)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		if v != "" {
			request.Header.Set(k, v)
		}
	}
	return request, nil
}

func (client *Client) endpoint(path string) (*url.URL, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, errors.New("API path must start with /")
	}
	reference, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("parse API path: %w", err)
	}
	if reference.IsAbs() || reference.Host != "" {
		return nil, errors.New("API path must be relative")
	}
	return client.baseURL.ResolveReference(reference), nil
}

func (client *Client) translateAPIError(method string, apiError *APIError) *APIError {
	if apiError == nil {
		return nil
	}
	if apiError.StatusCode == http.StatusForbidden && method != http.MethodGet && method != http.MethodHead {
		if client.isReadOnlyToken() || strings.Contains(strings.ToLower(apiError.Message), "write scope") || strings.Contains(strings.ToLower(apiError.Message), "read-only") {
			apiError.StatusCode = http.StatusUnauthorized
		}
	}
	return apiError
}

func (client *Client) isReadOnlyToken() bool {
	client.mu.Lock()
	defer client.mu.Unlock()
	return client.account != nil && strings.EqualFold(client.account.TokenScope, "read")
}

func readAPIError(response *http.Response) *APIError {
	body, _ := io.ReadAll(io.LimitReader(response.Body, maxResponseSize))
	apiError := &APIError{
		StatusCode: response.StatusCode,
		Body:       strings.TrimSpace(string(body)),
		RetryAfter: retryAfterSeconds(response.Header.Get("Retry-After")),
	}
	var payload struct {
		Errors  map[string][]string `json:"errors"`
		Error   string              `json:"error"`
		Name    string              `json:"name"`
		Message string              `json:"message"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		if len(payload.Errors) > 0 {
			apiError.Errors = payload.Errors
		}
		if payload.Name != "" {
			apiError.Name = payload.Name
		}
		switch {
		case payload.Message != "":
			apiError.Message = payload.Message
		case payload.Error != "":
			apiError.Message = payload.Error
		}
	}
	return apiError
}

func apiResponseFrom(response *http.Response) APIResponse {
	return APIResponse{
		StatusCode:  response.StatusCode,
		Location:    response.Header.Get("Location"),
		ETag:        response.Header.Get("ETag"),
		Link:        response.Header.Get("Link"),
		ContentType: response.Header.Get("Content-Type"),
	}
}

func retryAfterSeconds(value string) int {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		return seconds
	}
	if at, err := http.ParseTime(value); err == nil {
		if seconds := int(time.Until(at).Seconds()); seconds > 0 {
			return seconds
		}
	}
	return 0
}
