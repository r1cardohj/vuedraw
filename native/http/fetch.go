package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/r1cardohj/vuedraw/native"
)

type nativeFetchRequest struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	Body      string            `json:"body"`
	TimeoutMS int               `json:"timeoutMs"`
}

type nativeFetchResponse struct {
	URL        string              `json:"url"`
	Status     int                 `json:"status"`
	StatusText string              `json:"statusText"`
	Headers    map[string][]string `json:"headers"`
	BodyText   string              `json:"bodyText"`
	BodyBase64 string              `json:"bodyBase64"`
}

// Register adds the HTTP commands to registry.
func Register(registry *native.Registry) {
	registry.MustRegister("http.fetch", native.StringHandler(executeNativeFetch))
}

func executeNativeFetch(payload string) (string, error) {
	request := nativeFetchRequest{Method: http.MethodGet, TimeoutMS: 30000}
	if err := json.Unmarshal([]byte(payload), &request); err != nil {
		return "", err
	}
	if request.URL == "" {
		return "", fmt.Errorf("fetch URL is required")
	}
	if request.Method == "" {
		request.Method = http.MethodGet
	}
	if request.TimeoutMS <= 0 {
		request.TimeoutMS = 30000
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(request.TimeoutMS)*time.Millisecond)
	defer cancel()
	httpRequest, err := http.NewRequestWithContext(ctx, request.Method, request.URL, strings.NewReader(request.Body))
	if err != nil {
		return "", err
	}
	for name, value := range request.Headers {
		httpRequest.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(nativeFetchResponse{
		URL:        response.Request.URL.String(),
		Status:     response.StatusCode,
		StatusText: http.StatusText(response.StatusCode),
		Headers:    response.Header,
		BodyText:   string(body),
		BodyBase64: base64.StdEncoding.EncodeToString(body),
	})
	return string(encoded), err
}
