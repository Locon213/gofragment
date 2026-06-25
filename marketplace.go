package gofragment

import "context"

type SearchOption func(*searchOpts)

type searchOpts struct {
	query      string
	sort       string
	filter     string
	collection string
	view       string
	attr       map[string][]string
	offsetID   string
	offset     int
}

func WithQuery(q string) SearchOption {
	return func(o *searchOpts) { o.query = q }
}
func WithSort(s SortOrder) SearchOption {
	return func(o *searchOpts) { o.sort = string(s) }
}
func WithFilter(f AuctionFilter) SearchOption {
	return func(o *searchOpts) { o.filter = string(f) }
}
func WithOffsetID(id string) SearchOption {
	return func(o *searchOpts) { o.offsetID = id }
}
func WithCollection(c string) SearchOption {
	return func(o *searchOpts) { o.collection = c }
}
func WithView(v string) SearchOption {
	return func(o *searchOpts) { o.view = v }
}
func WithAttr(attr map[string][]string) SearchOption {
	return func(o *searchOpts) { o.attr = attr }
}
func WithOffset(offset int) SearchOption {
	return func(o *searchOpts) { o.offset = offset }
}

func defaultSearchOpts() *searchOpts {
	return &searchOpts{}
}

func (c *Client) SearchUsernames(ctx context.Context, opts ...SearchOption) (*UsernamesResult, error) {
	o := defaultSearchOpts()
	for _, opt := range opts {
		opt(o)
	}

	data := map[string]any{"type": "usernames", "query": o.query}
	if o.sort != "" {
		data["sort"] = o.sort
	}
	if o.filter != "" {
		data["filter"] = o.filter
	}
	if o.offsetID != "" {
		data["offset_id"] = o.offsetID
	}

	result, err := c.Call(ctx, "searchAuctions", data, FragmentBaseURL)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); errStr != "" {
		return nil, errFragmentAPI(errStr)
	}

	htmlStr, _ := result["html"].(string)
	items := parseAuctionRows(htmlStr)

	nextOffsetID := ""
	if rawNoi, ok := result["next_offset_id"]; ok && rawNoi != nil {
		nextOffsetID = toString(rawNoi)
	}

	return &UsernamesResult{
		Items:        items,
		NextOffsetID: nextOffsetID,
	}, nil
}

func (c *Client) SearchNumbers(ctx context.Context, opts ...SearchOption) (*NumbersResult, error) {
	o := defaultSearchOpts()
	for _, opt := range opts {
		opt(o)
	}

	data := map[string]any{"type": "numbers", "query": o.query}
	if o.sort != "" {
		data["sort"] = o.sort
	}
	if o.filter != "" {
		data["filter"] = o.filter
	}
	if o.offsetID != "" {
		data["offset_id"] = o.offsetID
	}

	result, err := c.Call(ctx, "searchAuctions", data, NumbersPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); errStr != "" {
		return nil, errFragmentAPI(errStr)
	}

	htmlStr, _ := result["html"].(string)
	items := parseAuctionRows(htmlStr)

	nextOffsetID := ""
	if rawNoi, ok := result["next_offset_id"]; ok && rawNoi != nil {
		nextOffsetID = toString(rawNoi)
	}

	return &NumbersResult{
		Items:        items,
		NextOffsetID: nextOffsetID,
	}, nil
}

func (c *Client) SearchGifts(ctx context.Context, opts ...SearchOption) (*GiftsResult, error) {
	o := defaultSearchOpts()
	for _, opt := range opts {
		opt(o)
	}

	data := map[string]any{"type": "gifts", "query": o.query}
	if o.collection != "" {
		data["collection"] = o.collection
	}
	if o.sort != "" {
		data["sort"] = o.sort
	}
	if o.filter != "" {
		data["filter"] = o.filter
	}
	if o.view != "" {
		data["view"] = o.view
	}
	if len(o.attr) > 0 {
		for trait, values := range o.attr {
			data["attr["+trait+"]"] = values
		}
	}
	if o.offset > 0 {
		data["offset"] = o.offset
	}

	result, err := c.Call(ctx, "searchAuctions", data, GiftsPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); errStr != "" {
		return nil, errFragmentAPI(errStr)
	}

	htmlStr, _ := result["html"].(string)
	items, nextOffset, hasNext := parseGiftItems(htmlStr)

	return &GiftsResult{
		Items:      items,
		NextOffset: nextOffset,
		HasNext:    hasNext,
	}, nil
}
