package gofragment

import (
	"context"
	"html"
	"strings"
)

func stripPlus(number string) string {
	return strings.TrimLeft(number, "+")
}

func (c *Client) GetLoginCode(ctx context.Context, number string) (*LoginCodeResult, error) {
	clean := stripPlus(number)

	result, err := c.Call(ctx, "updateLoginCodes", map[string]any{
		"number":   clean,
		"lt":       "0",
		"from_app": "1",
	}, NumbersPage)
	if err != nil {
		return nil, err
	}

	htmlStr, _ := result["html"].(string)
	if htmlStr != "" {
		code, activeSessions := parseLoginCode(htmlStr)
		return &LoginCodeResult{
			Number:         number,
			Code:           code,
			ActiveSessions: activeSessions,
		}, nil
	}

	return &LoginCodeResult{
		Number:         number,
		Code:           "",
		ActiveSessions: 0,
	}, nil
}

func (c *Client) ToggleLoginCodes(ctx context.Context, number string, canReceive bool) error {
	clean := stripPlus(number)

	result, err := c.Call(ctx, "toggleLoginCodes", map[string]any{
		"number":      clean,
		"can_receive": boolToInt(canReceive),
	}, NumbersPage)
	if err != nil {
		return err
	}

	if errStr, _ := result["error"].(string); errStr != "" {
		return errFragmentAPI(html.UnescapeString(errStr))
	}

	return nil
}

func (c *Client) TerminateSessions(ctx context.Context, number string) (*TerminateSessionsResult, error) {
	clean := stripPlus(number)

	confirmation, err := c.Call(ctx, "terminatePhoneSessions", map[string]any{
		"number": clean,
	}, NumbersPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := confirmation["error"].(string); errStr != "" {
		return nil, ErrTerminateFailed(number, errFragmentAPI(html.UnescapeString(errStr)))
	}

	terminateHash, _ := confirmation["terminate_hash"].(string)
	if terminateHash == "" {
		return nil, ErrNumberNotOwned(number)
	}

	result, err := c.Call(ctx, "terminatePhoneSessions", map[string]any{
		"number":          clean,
		"terminate_hash":  terminateHash,
	}, NumbersPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); errStr != "" {
		return nil, ErrTerminateFailed(number, errFragmentAPI(html.UnescapeString(errStr)))
	}

	msg, _ := result["msg"].(string)
	return &TerminateSessionsResult{
		Number:  number,
		Message: msg,
	}, nil
}
