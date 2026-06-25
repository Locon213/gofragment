package gofragment

import (
	"context"
	"errors"
	"testing"
)

func TestGetLoginCode_WithCode(t *testing.T) {
	c, transport, _ := newTestClient(t)

	html := `<table>
		<tr><td class="table-cell-value">12345</td></tr>
		<tr><td>session data</td></tr>
	</table>`

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("updateLoginCodes", map[string]any{
		"html": html,
	})

	result, err := c.GetLoginCode(context.Background(), "+1234567890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Number != "+1234567890" {
		t.Errorf("Number = %q, want +1234567890", result.Number)
	}
	if result.Code != "12345" {
		t.Errorf("Code = %q, want 12345", result.Code)
	}
	if result.ActiveSessions != 2 {
		t.Errorf("ActiveSessions = %d, want 2", result.ActiveSessions)
	}
}

func TestGetLoginCode_NoCode(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("updateLoginCodes", map[string]any{
		"html": "",
	})

	result, err := c.GetLoginCode(context.Background(), "+1234567890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Code != "" {
		t.Errorf("Code = %q, want empty", result.Code)
	}
	if result.ActiveSessions != 0 {
		t.Errorf("ActiveSessions = %d, want 0", result.ActiveSessions)
	}
}

func TestGetLoginCode_StripsPlus(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("updateLoginCodes", map[string]any{
		"html": "",
	})

	_, err := c.GetLoginCode(context.Background(), "++1234567890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestToggleLoginCodes_Success(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("toggleLoginCodes", map[string]any{})

	err := c.ToggleLoginCodes(context.Background(), "+1234567890", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestToggleLoginCodes_Disable(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("toggleLoginCodes", map[string]any{})

	err := c.ToggleLoginCodes(context.Background(), "+1234567890", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestToggleLoginCodes_Error(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("toggleLoginCodes", map[string]any{
		"error": "Number not found",
	})

	err := c.ToggleLoginCodes(context.Background(), "+9999999999", true)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestTerminateSessions_Success(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("terminatePhoneSessions", map[string]any{
		"terminate_hash": "terminate_hash_abc",
	})
	transport.addAPIResponse("terminatePhoneSessions", map[string]any{
		"msg": "Sessions terminated successfully",
	})

	result, err := c.TerminateSessions(context.Background(), "+1234567890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Number != "+1234567890" {
		t.Errorf("Number = %q, want +1234567890", result.Number)
	}
	if result.Message != "Sessions terminated successfully" {
		t.Errorf("Message = %q, want %q", result.Message, "Sessions terminated successfully")
	}
}

func TestTerminateSessions_NumberNotOwned(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("terminatePhoneSessions", map[string]any{})

	_, err := c.TerminateSessions(context.Background(), "+9999999999")
	if err == nil {
		t.Fatal("expected error")
	}
	var numErr *AnonymousNumberError
	if !errors.As(err, &numErr) {
		t.Errorf("expected AnonymousNumberError, got %T: %v", err, err)
	}
}

func TestTerminateSessions_ErrorInConfirmation(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("terminatePhoneSessions", map[string]any{
		"error": "Access denied",
	})

	_, err := c.TerminateSessions(context.Background(), "+1234567890")
	if err == nil {
		t.Fatal("expected error")
	}
	var numErr *AnonymousNumberError
	if !errors.As(err, &numErr) {
		t.Errorf("expected AnonymousNumberError, got %T: %v", err, err)
	}
}

func TestTerminateSessions_ErrorInFinalCall(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("terminatePhoneSessions", map[string]any{
		"terminate_hash": "terminate_hash_abc",
	})
	transport.addAPIResponse("terminatePhoneSessions", map[string]any{
		"error": "Failed to terminate",
	})

	_, err := c.TerminateSessions(context.Background(), "+1234567890")
	if err == nil {
		t.Fatal("expected error")
	}
	var numErr *AnonymousNumberError
	if !errors.As(err, &numErr) {
		t.Errorf("expected AnonymousNumberError, got %T: %v", err, err)
	}
}
