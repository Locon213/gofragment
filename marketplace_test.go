package gofragment

import (
	"context"
	"errors"
	"testing"
)

func TestSearchUsernames_Basic(t *testing.T) {
	c, transport, _ := newTestClient(t)

	html := `<tr class="tm-row-selectable"><td><a href="/username/coolname"><div class="table-cell-value tm-value">@coolname</div></a></td><td><div class="tm-value icon-ton">5</div><time datetime="2026-06-01T12:00:00+00:00" data-relative="text"></time></td><td><div class="tm-value">On auction</div></td></tr>`

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": html,
	})

	result, err := c.SearchUsernames(context.Background(), WithQuery("coolname"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items))
	}
	if result.Items[0].Slug != "username/coolname" {
		t.Errorf("Slug = %q, want %q", result.Items[0].Slug, "username/coolname")
	}
}

func TestSearchUsernames_Empty(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	result, err := c.SearchUsernames(context.Background(), WithQuery("zzz_no_results"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

func TestSearchUsernames_WithSortAndFilter(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	_, err := c.SearchUsernames(context.Background(),
		WithQuery("durov"),
		WithSort(SortPriceDesc),
		WithFilter(FilterAuction),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSearchUsernames_WithOffsetID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html":             "",
		"next_offset_id":   "offset_99",
	})

	result, err := c.SearchUsernames(context.Background(),
		WithQuery("durov"),
		WithOffsetID("offset_10"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.NextOffsetID != "offset_99" {
		t.Errorf("NextOffsetID = %q, want %q", result.NextOffsetID, "offset_99")
	}
}

func TestSearchUsernames_Error(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"error": "Something went wrong",
	})

	_, err := c.SearchUsernames(context.Background(), WithQuery("test"))
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestSearchUsernames_DefaultQuery(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	result, err := c.SearchUsernames(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

func TestSearchNumbers_Basic(t *testing.T) {
	c, transport, _ := newTestClient(t)

	html := `<tr class="tm-row-selectable"><td><a href="/number/1234567890"><div class="tm-value">+1 234 567 890</div></a></td><td><div class="tm-value icon-ton">100</div><time datetime="2026-01-01" data-relative="text"></time></td><td><div class="tm-value">On auction</div></td></tr>`

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": html,
	})

	result, err := c.SearchNumbers(context.Background(), WithQuery("123"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items))
	}
	if result.Items[0].Slug != "number/1234567890" {
		t.Errorf("Slug = %q, want %q", result.Items[0].Slug, "number/1234567890")
	}
}

func TestSearchNumbers_Empty(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	result, err := c.SearchNumbers(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
}

func TestSearchNumbers_WithOffsetID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html":           "",
		"next_offset_id": "num_offset_5",
	})

	result, err := c.SearchNumbers(context.Background(), WithOffsetID("num_offset_0"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.NextOffsetID != "num_offset_5" {
		t.Errorf("NextOffsetID = %q, want %q", result.NextOffsetID, "num_offset_5")
	}
}

func TestSearchNumbers_Error(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(NumbersPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"error": "Rate limit exceeded",
	})

	_, err := c.SearchNumbers(context.Background(), WithQuery("test"))
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestSearchGifts_Basic(t *testing.T) {
	c, transport, _ := newTestClient(t)

	html := `<a class="tm-grid-item" href="/gift/plush_panda"><span class="item-name">Plush Panda</span><span class="item-num">#42</span><div class="tm-grid-item-value icon-ton">50</div><div class="tm-grid-item-status">On sale</div><time datetime="2026-01-15T10:00:00+00:00"></time></a>`

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": html,
	})

	result, err := c.SearchGifts(context.Background(), WithQuery("panda"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items))
	}
	if result.Items[0].Slug != "gift/plush_panda" {
		t.Errorf("Slug = %q, want %q", result.Items[0].Slug, "gift/plush_panda")
	}
	if result.Items[0].Name != "Plush Panda #42" {
		t.Errorf("Name = %q, want %q", result.Items[0].Name, "Plush Panda #42")
	}
}

func TestSearchGifts_WithNextOffset(t *testing.T) {
	c, transport, _ := newTestClient(t)

	html := `<a class="tm-grid-item" href="/gift/test"><span class="item-name">Test</span><div class="tm-grid-item-value icon-ton">10</div><div class="tm-grid-item-status">On sale</div></a><div data-next-offset="20"></div>`

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": html,
	})

	result, err := c.SearchGifts(context.Background(), WithQuery("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.HasNext {
		t.Error("expected HasNext=true")
	}
	if result.NextOffset != 20 {
		t.Errorf("NextOffset = %d, want 20", result.NextOffset)
	}
}

func TestSearchGifts_WithCollection(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	_, err := c.SearchGifts(context.Background(),
		WithCollection("plush"),
		WithSort(SortPriceAsc),
		WithFilter(FilterSale),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSearchGifts_WithOffset(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	_, err := c.SearchGifts(context.Background(), WithOffset(20))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSearchGifts_WithAttr(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	_, err := c.SearchGifts(context.Background(),
		WithAttr(map[string][]string{"theme": {"winter", "summer"}}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSearchGifts_Empty(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"html": "",
	})

	result, err := c.SearchGifts(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Items) != 0 {
		t.Errorf("expected 0 items, got %d", len(result.Items))
	}
	if result.HasNext {
		t.Error("expected HasNext=false")
	}
}

func TestSearchGifts_Error(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(GiftsPage)
	transport.addAPIResponse("searchAuctions", map[string]any{
		"error": "Invalid query",
	})

	_, err := c.SearchGifts(context.Background(), WithQuery("test"))
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}
