package gofragment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var hashRe = regexp.MustCompile(`(?:https://fragment\.com)?/api\?hash=([a-f0-9]+)`)

func buildCookieHeader(cookies map[string]string) string {
	parts := make([]string, 0, len(cookies))
	for k, v := range cookies {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, "; ")
}

func pageHeaders(base map[string]string) map[string]string {
	h := make(map[string]string, len(base)+5)
	for k, v := range base {
		if k != "accept" && k != "accept-encoding" && k != "content-type" && k != "x-requested-with" && k != "x-aj-referer" {
			h[k] = v
		}
	}
	h["accept"] = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
	h["referer"] = FragmentBaseURL + "/"
	h["sec-fetch-dest"] = "document"
	h["sec-fetch-mode"] = "navigate"
	h["upgrade-insecure-requests"] = "1"
	return h
}

func apiHeaders(base map[string]string, pageURL string) map[string]string {
	h := make(map[string]string, len(base)+2)
	for k, v := range base {
		h[k] = v
	}
	h["referer"] = pageURL
	h["x-aj-referer"] = pageURL
	return h
}

func getFragmentHash(ctx context.Context, httpClient *http.Client, cookies map[string]string, headers map[string]string, pageURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return "", ErrBadStatus(0, pageURL)
	}
	req.Header = make(http.Header)
	for k, v := range pageHeaders(headers) {
		req.Header.Set(k, v)
	}
	req.Header.Set("Cookie", buildCookieHeader(cookies))

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", ErrBadStatus(0, pageURL)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", ErrBadStatus(resp.StatusCode, pageURL)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", ErrHashNotFound(pageURL)
	}

	match := hashRe.FindSubmatch(body)
	if match == nil {
		return "", ErrHashNotFound(pageURL)
	}
	return string(match[1]), nil
}

func encodeFormData(data map[string]any) string {
	values := url.Values{}
	for key, value := range data {
		switch v := value.(type) {
		case string:
			values.Set(key, v)
		case int:
			values.Set(key, strconv.Itoa(v))
		case int64:
			values.Set(key, strconv.FormatInt(v, 10))
		case bool:
			if v {
				values.Set(key, "1")
			} else {
				values.Set(key, "0")
			}
		case []string:
			for _, s := range v {
				values.Add(key, s)
			}
		case nil:
			values.Set(key, "")
		default:
			b, _ := json.Marshal(v)
			values.Set(key, string(b))
		}
	}
	return values.Encode()
}

func parseJSONResponse(body []byte, context string) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, ErrUnparseable(context, err)
	}
	return result, nil
}

func fragmentRequest(ctx context.Context, httpClient *http.Client, cookies map[string]string, fragmentHash string, headers map[string]string, data map[string]any) (map[string]any, error) {
	apiURL := fmt.Sprintf("%s/api?hash=%s", FragmentBaseURL, fragmentHash)
	method := fmt.Sprint(data["method"])
	if method == "" || method == "<nil>" {
		method = "request"
	}

	for attempt := 0; attempt < 3; attempt++ {
		body := encodeFormData(data)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, strings.NewReader(body))
		if err != nil {
			return nil, ErrBadStatus(0, apiURL)
		}
		req.Header = make(http.Header)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		req.Header.Set("Cookie", buildCookieHeader(cookies))

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, ErrBadStatus(0, apiURL)
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == 429 && attempt < 2 {
			sleepDuration := time.Duration(1+attempt) * time.Second
			sleepDuration += time.Duration(rand.Float64()*500) * time.Millisecond
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleepDuration):
			}
			continue
		}
		if resp.StatusCode != 200 {
			return nil, ErrBadStatus(resp.StatusCode, FragmentBaseURL+"/api")
		}
		return parseJSONResponse(respBody, method)
	}
	return nil, ErrBadStatus(429, FragmentBaseURL+"/api")
}

func executeTransactionRequest(ctx context.Context, httpClient *http.Client, cookies map[string]string, headers map[string]string, txData map[string]any, fragmentHash string) (map[string]any, error) {
	transaction, err := fragmentRequest(ctx, httpClient, cookies, fragmentHash, headers, txData)
	if err != nil {
		return nil, err
	}
	if needVerify, _ := transaction["need_verify"].(bool); needVerify {
		return nil, ErrKYCRequired()
	}
	return transaction, nil
}

var _ = bytes.NewReader
