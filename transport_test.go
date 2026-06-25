package gofragment

import (
	"errors"
	"testing"
)

func TestBuildCookieHeader(t *testing.T) {
	cookies := map[string]string{
		"stel_ssid":  "abc",
		"stel_token": "xyz",
	}
	header := buildCookieHeader(cookies)
	if header == "" {
		t.Error("expected non-empty header")
	}
	if !contains(header, "stel_ssid=abc") {
		t.Errorf("header should contain stel_ssid=abc: %q", header)
	}
	if !contains(header, "stel_token=xyz") {
		t.Errorf("header should contain stel_token=xyz: %q", header)
	}
}

func TestBuildCookieHeader_Empty(t *testing.T) {
	header := buildCookieHeader(map[string]string{})
	if header != "" {
		t.Errorf("expected empty header, got %q", header)
	}
}

func TestPageHeaders(t *testing.T) {
	h := pageHeaders(BaseHeaders)
	if h["accept"] != "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8" {
		t.Errorf("page headers should have html accept: %q", h["accept"])
	}
	if h["sec-fetch-dest"] != "document" {
		t.Errorf("expected sec-fetch-dest=document, got %q", h["sec-fetch-dest"])
	}
	if h["sec-fetch-mode"] != "navigate" {
		t.Errorf("expected sec-fetch-mode=navigate, got %q", h["sec-fetch-mode"])
	}
	if _, exists := h["content-type"]; exists {
		t.Error("page headers should not have content-type")
	}
	if _, exists := h["x-requested-with"]; exists {
		t.Error("page headers should not have x-requested-with")
	}
}

func TestAPIHeaders(t *testing.T) {
	pageURL := FragmentBaseURL + "/stars/buy"
	h := apiHeaders(BaseHeaders, pageURL)
	if h["referer"] != pageURL {
		t.Errorf("referer = %q, want %q", h["referer"], pageURL)
	}
	if h["x-aj-referer"] != pageURL {
		t.Errorf("x-aj-referer = %q, want %q", h["x-aj-referer"], pageURL)
	}
}

func TestEncodeFormData_String(t *testing.T) {
	data := map[string]any{"method": "test", "query": "hello"}
	result := encodeFormData(data)
	if !contains(result, "method=test") {
		t.Errorf("expected method=test in: %q", result)
	}
	if !contains(result, "query=hello") {
		t.Errorf("expected query=hello in: %q", result)
	}
}

func TestEncodeFormData_Int(t *testing.T) {
	data := map[string]any{"amount": 500}
	result := encodeFormData(data)
	if !contains(result, "amount=500") {
		t.Errorf("expected amount=500 in: %q", result)
	}
}

func TestEncodeFormData_Int64(t *testing.T) {
	data := map[string]any{"value": int64(9999999999)}
	result := encodeFormData(data)
	if !contains(result, "value=9999999999") {
		t.Errorf("expected value=9999999999 in: %q", result)
	}
}

func TestEncodeFormData_Bool(t *testing.T) {
	data := map[string]any{"flag_true": true, "flag_false": false}
	result := encodeFormData(data)
	if !contains(result, "flag_true=1") {
		t.Errorf("expected flag_true=1 in: %q", result)
	}
	if !contains(result, "flag_false=0") {
		t.Errorf("expected flag_false=0 in: %q", result)
	}
}

func TestEncodeFormData_StringSlice(t *testing.T) {
	data := map[string]any{"tags": []string{"a", "b", "c"}}
	result := encodeFormData(data)
	if !contains(result, "tags=a") {
		t.Errorf("expected tags=a in: %q", result)
	}
	if !contains(result, "tags=b") {
		t.Errorf("expected tags=b in: %q", result)
	}
	if !contains(result, "tags=c") {
		t.Errorf("expected tags=c in: %q", result)
	}
}

func TestEncodeFormData_Nil(t *testing.T) {
	data := map[string]any{"empty": nil}
	result := encodeFormData(data)
	if !contains(result, "empty=") {
		t.Errorf("expected empty= in: %q", result)
	}
}

func TestEncodeFormData_Default(t *testing.T) {
	data := map[string]any{"obj": map[string]any{"key": "val"}}
	result := encodeFormData(data)
	if !contains(result, "obj=") {
		t.Errorf("expected obj= in: %q", result)
	}
}

func TestParseJSONResponse_Valid(t *testing.T) {
	body := []byte(`{"status":"ok","data":42}`)
	result, err := parseJSONResponse(body, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["status"] != "ok" {
		t.Errorf("status = %v, want ok", result["status"])
	}
}

func TestParseJSONResponse_Invalid(t *testing.T) {
	body := []byte(`{not valid json}`)
	_, err := parseJSONResponse(body, "test")
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	var parseErr *ParseError
	if !errors.As(err, &parseErr) {
		t.Errorf("expected ParseError, got %T: %v", err, err)
	}
}

func TestExtractMessage_Valid(t *testing.T) {
	txData := map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "100000000"},
			},
		},
	}
	msg, err := extractMessage(txData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg["address"] != "0:abc" {
		t.Errorf("address = %v, want 0:abc", msg["address"])
	}
}

func TestExtractMessage_NoTransaction(t *testing.T) {
	txData := map[string]any{}
	_, err := extractMessage(txData)
	if err == nil {
		t.Fatal("expected error")
	}
	var txErr *TransactionError
	if !errors.As(err, &txErr) {
		t.Errorf("expected TransactionError, got %T: %v", err, err)
	}
}

func TestExtractMessage_TransactionNotMap(t *testing.T) {
	txData := map[string]any{"transaction": "not a map"}
	_, err := extractMessage(txData)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExtractMessage_NoMessages(t *testing.T) {
	txData := map[string]any{
		"transaction": map[string]any{},
	}
	_, err := extractMessage(txData)
	if err == nil {
		t.Fatal("expected error for missing messages")
	}
}

func TestExtractMessage_EmptyMessages(t *testing.T) {
	txData := map[string]any{
		"transaction": map[string]any{
			"messages": []any{},
		},
	}
	_, err := extractMessage(txData)
	if err == nil {
		t.Fatal("expected error for empty messages")
	}
}

func TestExtractMessage_MessageNotMap(t *testing.T) {
	txData := map[string]any{
		"transaction": map[string]any{
			"messages": []any{"not a map"},
		},
	}
	_, err := extractMessage(txData)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCheckGramBalance_Sufficient(t *testing.T) {
	err := checkGramBalance(10.0, 1.0, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckGramBalance_Insufficient(t *testing.T) {
	err := checkGramBalance(0.1, 5.0, 0)
	if err == nil {
		t.Fatal("expected error for insufficient balance")
	}
	var wErr *WalletError
	if !errors.As(err, &wErr) {
		t.Errorf("expected WalletError, got %T: %v", err, err)
	}
}

func TestCheckGramBalance_BelowMinimum(t *testing.T) {
	err := checkGramBalance(0.2, 0.1, 0)
	if err == nil {
		t.Fatal("expected error for balance below minimum")
	}
}

func TestCheckGramBalance_RequiredAmountHigher(t *testing.T) {
	err := checkGramBalance(5.0, 1.0, 10.0)
	if err == nil {
		t.Fatal("expected error when required amount exceeds balance")
	}
}

func TestMax(t *testing.T) {
	if max(3.0, 5.0) != 5.0 {
		t.Error("max(3, 5) should be 5")
	}
	if max(7.0, 2.0) != 7.0 {
		t.Error("max(7, 2) should be 7")
	}
	if max(-1.0, -5.0) != -1.0 {
		t.Error("max(-1, -5) should be -1")
	}
}

func TestCleanDecode_EmptyString(t *testing.T) {
	decoded, err := cleanDecode("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if decoded.text != "" {
		t.Errorf("text = %q, want empty", decoded.text)
	}
	if decoded.kind != payloadText {
		t.Errorf("kind = %v, want payloadText", decoded.kind)
	}
}

func TestCleanDecode_WhitespaceOnly(t *testing.T) {
	decoded, err := cleanDecode("   ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if decoded.text != "" {
		t.Errorf("text = %q, want empty", decoded.text)
	}
}

func TestRoundFloat(t *testing.T) {
	cases := []struct {
		input    float64
		decimals int
		expected float64
	}{
		{3.14159265, 4, 3.1415},
		{1.55555, 2, 1.55},
		{0.0, 0, 0.0},
		{10.999, 2, 10.99},
	}
	for _, tc := range cases {
		if got := roundFloat(tc.input, tc.decimals); got != tc.expected {
			t.Errorf("roundFloat(%v, %d) = %v, want %v", tc.input, tc.decimals, got, tc.expected)
		}
	}
}
