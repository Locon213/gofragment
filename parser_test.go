package gofragment

import "testing"

func TestParseAuctionRows_SingleRow(t *testing.T) {
	html := `<tr class="tm-row-selectable"><td><a href="/username/coolname" class="table-cell"><div class="table-cell-value tm-value">@coolname</div><div class="table-cell-status-thin thin-only tm-status-avail">On auction</div></a></td><td><div class="table-cell-value tm-value icon-before icon-ton">5</div><time datetime="2026-06-01T12:00:00+00:00" data-relative="text">2 days</time></td><td><div class="table-cell-value tm-value tm-status-avail">On auction</div></td></tr>`

	items := parseAuctionRows(html)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Slug != "username/coolname" {
		t.Errorf("Slug = %q, want %q", items[0].Slug, "username/coolname")
	}
	if items[0].Price != "5.00" {
		t.Errorf("Price = %q, want %q", items[0].Price, "5.00")
	}
	if items[0].Date != "2026-06-01T12:00:00+00:00" {
		t.Errorf("Date = %q, want %q", items[0].Date, "2026-06-01T12:00:00+00:00")
	}
}

func TestParseAuctionRows_MultipleRows(t *testing.T) {
	html := `<tr class="tm-row-selectable"><td><a href="/username/name1"><div class="table-cell-value tm-value">@name1</div></a></td><td><div class="tm-value icon-ton">10</div><time datetime="2026-01-01" data-relative="text"></time></td><td><div class="tm-value">On auction</div></td></tr><tr class="tm-row-selectable"><td><a href="/username/name2"><div class="table-cell-value tm-value">@name2</div></a></td><td><div class="tm-value icon-ton">20</div><time datetime="2026-02-02" data-relative="text"></time></td><td><div class="tm-value">Sold</div></td></tr>`

	items := parseAuctionRows(html)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Name != "@name1" {
		t.Errorf("items[0].Name = %q, want @name1", items[0].Name)
	}
	if items[1].Name != "@name2" {
		t.Errorf("items[1].Name = %q, want @name2", items[1].Name)
	}
}

func TestParseAuctionRows_EmptyHTML(t *testing.T) {
	items := parseAuctionRows("")
	if items != nil {
		t.Errorf("expected nil for empty HTML, got %v", items)
	}
}

func TestParseAuctionRows_NoSelectableRows(t *testing.T) {
	html := `<tr><td>no selectable class</td></tr>`
	items := parseAuctionRows(html)
	if len(items) != 0 {
		t.Errorf("expected 0 items, got %d", len(items))
	}
}

func TestParseAuctionRows_RowWithoutHref(t *testing.T) {
	html := `<tr class="tm-row-selectable">
		<td><div class="tm-value">no href here</div></td>
	</tr>`
	items := parseAuctionRows(html)
	if len(items) != 0 {
		t.Errorf("expected 0 items for row without href, got %d", len(items))
	}
}

func TestParseAuctionRows_NumberHref(t *testing.T) {
	html := `<tr class="tm-row-selectable"><td><a href="/number/1234567890"><div class="table-cell-value tm-value">+1 234 567 890</div></a></td><td><div class="tm-value icon-ton">100</div><time datetime="2026-03-03" data-relative="text"></time></td><td><div class="tm-value">On auction</div></td></tr>`

	items := parseAuctionRows(html)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Slug != "number/1234567890" {
		t.Errorf("Slug = %q, want %q", items[0].Slug, "number/1234567890")
	}
}

func TestParseAuctionRows_PriceWithComma(t *testing.T) {
	html := `<tr class="tm-row-selectable"><td><a href="/username/test"><div class="table-cell-value tm-value">@test</div></a></td><td><div class="tm-value icon-before icon-ton">1,234.56</div><time datetime="2026-01-01" data-relative="text"></time></td><td><div class="tm-value">On auction</div></td></tr>`

	items := parseAuctionRows(html)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Price != "1234.56" {
		t.Errorf("Price = %q, want %q", items[0].Price, "1234.56")
	}
}

func TestParseAuctionRows_ShortDatetime(t *testing.T) {
	html := `<tr class="tm-row-selectable"><td><a href="/username/test"><div class="tm-value">@test</div></a></td><td><div class="tm-value icon-ton">5</div><time datetime="2026-05-05" data-relative="short-text"></time></td><td><div class="tm-value">On auction</div></td></tr>`

	items := parseAuctionRows(html)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Date != "2026-05-05" {
		t.Errorf("Date = %q, want %q", items[0].Date, "2026-05-05")
	}
}

func TestParseGiftItems_SingleItem(t *testing.T) {
	html := `<a class="tm-grid-item" href="/gift/plush_panda"><span class="item-name">Plush Panda</span><span class="item-num">#42</span><div class="tm-grid-item-value icon-ton">50</div><div class="tm-grid-item-status">On sale</div><time datetime="2026-01-15T10:00:00+00:00"></time></a>`

	items, nextOffset, hasNext := parseGiftItems(html)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Slug != "gift/plush_panda" {
		t.Errorf("Slug = %q, want %q", items[0].Slug, "gift/plush_panda")
	}
	if items[0].Name != "Plush Panda #42" {
		t.Errorf("Name = %q, want %q", items[0].Name, "Plush Panda #42")
	}
	if items[0].Price != "50.00" {
		t.Errorf("Price = %q, want %q", items[0].Price, "50.00")
	}
	if items[0].Status != "On sale" {
		t.Errorf("Status = %q, want %q", items[0].Status, "On sale")
	}
	if nextOffset != 0 || hasNext {
		t.Errorf("expected no next offset, got offset=%d hasNext=%v", nextOffset, hasNext)
	}
}

func TestParseGiftItems_WithNextOffset(t *testing.T) {
	html := `<a class="tm-grid-item" href="/gift/test1"><span class="item-name">Test</span><div class="tm-grid-item-value icon-ton">10</div><div class="tm-grid-item-status">On sale</div></a><div data-next-offset="20"></div>`

	items, nextOffset, hasNext := parseGiftItems(html)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if nextOffset != 20 {
		t.Errorf("nextOffset = %d, want 20", nextOffset)
	}
	if !hasNext {
		t.Error("expected hasNext=true")
	}
}

func TestParseGiftItems_EmptyHTML(t *testing.T) {
	items, nextOffset, hasNext := parseGiftItems("")
	if len(items) != 0 {
		t.Errorf("expected 0 items, got %d", len(items))
	}
	if nextOffset != 0 || hasNext {
		t.Errorf("expected no next, got offset=%d hasNext=%v", nextOffset, hasNext)
	}
}

func TestParseGiftItems_NoHref(t *testing.T) {
	html := `<a class="tm-grid-item"><span class="item-name">No link</span></a>`
	items, _, _ := parseGiftItems(html)
	if len(items) != 0 {
		t.Errorf("expected 0 items without href, got %d", len(items))
	}
}

func TestParseLoginCode_WithCode(t *testing.T) {
	html := `<table>
		<tr><td class="table-cell-value">12345</td></tr>
		<tr><td>session data</td></tr>
	</table>`

	code, sessions := parseLoginCode(html)
	if code != "12345" {
		t.Errorf("code = %q, want %q", code, "12345")
	}
	if sessions != 2 {
		t.Errorf("sessions = %d, want 2", sessions)
	}
}

func TestParseLoginCode_NoCode(t *testing.T) {
	html := `<table><tr><td>no code here</td></tr></table>`
	code, _ := parseLoginCode(html)
	if code != "" {
		t.Errorf("code = %q, want empty", code)
	}
}

func TestParseLoginCode_EmptyHTML(t *testing.T) {
	code, sessions := parseLoginCode("")
	if code != "" {
		t.Errorf("code = %q, want empty", code)
	}
	if sessions != 0 {
		t.Errorf("sessions = %d, want 0", sessions)
	}
}
