package gofragment

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	rowBlockRe = regexp.MustCompile(`<tr\b[^>]*class="[^"]*tm-row-selectable[^"]*"[^>]*>(.*?)</tr>`)
	hrefRe     = regexp.MustCompile(`href="(/(?:username|number|nft)/([^"]+))"`)
	valueRe    = regexp.MustCompile(`class="[^"]*tm-value[^"]*"[^>]*>\s*([^<]+?)\s*<`)
	priceRe    = regexp.MustCompile(`icon-before\s+icon-ton[^>]*>\s*([0-9][^<]*?)\s*<`)
	datetimeRe = regexp.MustCompile(`<time[^>]+datetime="([^"]+)"[^>]*data-relative="text"[^>]*>`)
	datetimeShortRe = regexp.MustCompile(`<time[^>]+datetime="([^"]+)"[^>]*data-relative="short-text"[^>]*>`)
	numericRe  = regexp.MustCompile(`^\+?[\d,. ]+$`)

	gridItemRe    = regexp.MustCompile(`<a\b[^>]*class="[^"]*tm-grid-item[^"]*"[^>]*>(.*?)</a>`)
	gridHrefRe    = regexp.MustCompile(`href="(/gift/([^?"]+))`)
	gridNameRe    = regexp.MustCompile(`class="item-name">([^<]+)<`)
	gridNumRe     = regexp.MustCompile(`class="item-num">[^#]*#(\w+)<`)
	gridPriceRe   = regexp.MustCompile(`class="[^"]*tm-grid-item-value[^"]*icon-ton[^"]*"[^>]*>\s*([0-9][^<]*?)\s*<`)
	gridStatusRe  = regexp.MustCompile(`class="[^"]*tm-grid-item-status[^"]*"[^>]*>\s*([^<]+?)\s*<`)
	gridDatetimeRe = regexp.MustCompile(`<time[^>]+datetime="([^"]+)"`)

	codeRe = regexp.MustCompile(`class="[^"]*table-cell-value[^"]*"[^>]*>([^<]+)<`)
	rowRe  = regexp.MustCompile(`<tr[\s>]`)
)

func parseAuctionRows(htmlStr string) []AuctionItem {
	var items []AuctionItem
	for _, match := range rowBlockRe.FindAllStringSubmatch(htmlStr, -1) {
		row := match[1]

		hrefM := hrefRe.FindStringSubmatch(row)
		if hrefM == nil {
			continue
		}
		slug := strings.TrimLeft(hrefM[1], "/")

		var values []string
		for _, m := range valueRe.FindAllStringSubmatch(row, -1) {
			values = append(values, strings.TrimSpace(m[1]))
		}
		name := slug
		if len(values) > 0 {
			name = values[0]
		}

		status := ""
		for _, v := range values[1:] {
			if v != "" && v != "Unknown" && !strings.HasPrefix(v, "@") && !numericRe.MatchString(v) {
				status = v
				break
			}
		}

		price := ""
		if priceM := priceRe.FindStringSubmatch(row); priceM != nil {
			rawPrice := strings.ReplaceAll(strings.TrimSpace(priceM[1]), ",", "")
			if f, err := strconv.ParseFloat(rawPrice, 64); err == nil {
				price = strconv.FormatFloat(f, 'f', 2, 64)
			} else {
				price = rawPrice
			}
		}

		date := ""
		if timeM := datetimeRe.FindStringSubmatch(row); timeM != nil {
			date = timeM[1]
		} else if timeM := datetimeShortRe.FindStringSubmatch(row); timeM != nil {
			date = timeM[1]
		}

		items = append(items, AuctionItem{
			Slug:   slug,
			Name:   name,
			Status: status,
			Price:  price,
			Date:   date,
		})
	}
	return items
}

func parseGiftItems(htmlStr string) ([]AuctionItem, int, bool) {
	var items []AuctionItem
	for _, match := range gridItemRe.FindAllStringSubmatch(htmlStr, -1) {
		block := match[0]

		hrefM := gridHrefRe.FindStringSubmatch(block)
		if hrefM == nil {
			continue
		}
		slug := strings.TrimLeft(hrefM[1], "/")

		itemName := slug
		if nameM := gridNameRe.FindStringSubmatch(block); nameM != nil {
			itemName = strings.TrimSpace(nameM[1])
		}
		if numM := gridNumRe.FindStringSubmatch(block); numM != nil {
			itemName += " #" + numM[1]
		}

		status := ""
		if statusM := gridStatusRe.FindStringSubmatch(block); statusM != nil {
			status = strings.TrimSpace(statusM[1])
		}

		price := ""
		if priceM := gridPriceRe.FindStringSubmatch(block); priceM != nil {
			rawPrice := strings.ReplaceAll(strings.TrimSpace(priceM[1]), ",", "")
			if f, err := strconv.ParseFloat(rawPrice, 64); err == nil {
				price = strconv.FormatFloat(f, 'f', 2, 64)
			} else {
				price = rawPrice
			}
		}

		date := ""
		if timeM := gridDatetimeRe.FindStringSubmatch(block); timeM != nil {
			date = timeM[1]
		}

		items = append(items, AuctionItem{
			Slug:   slug,
			Name:   itemName,
			Status: status,
			Price:  price,
			Date:   date,
		})
	}

	nextOffset := 0
	hasNext := false
	if offsetM := regexp.MustCompile(`data-next-offset="(\d+)"`).FindStringSubmatch(htmlStr); offsetM != nil {
		nextOffset, _ = strconv.Atoi(offsetM[1])
		hasNext = true
	}

	return items, nextOffset, hasNext
}

func parseLoginCode(htmlStr string) (string, int) {
	code := ""
	if match := codeRe.FindStringSubmatch(htmlStr); match != nil {
		code = strings.TrimSpace(match[1])
	}
	activeSessions := len(rowRe.FindAllString(htmlStr, -1))
	return code, activeSessions
}
