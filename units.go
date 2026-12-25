package catastrogps

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const MaxUnitPages = 1000

var ErrUnexpectedNotModified = errors.New("catastrogps: the API answered 304 for a page that was not in the previous import")

func (c *Client) UnitsPage(ctx context.Context, refcat14 string, opts UnitsPageOptions) (*UnitsPage, error) {
	path, err := parcelPath(refcat14, "/units")
	if err != nil {
		return nil, err
	}
	q := countryQuery(opts.Country)
	setIf(q, "cursor", opts.Cursor)
	resp, err := c.do(ctx, request{method: http.MethodGet, path: path, query: q, ifNoneMatch: opts.IfNoneMatch})
	if err != nil {
		return nil, err
	}
	page := &UnitsPage{Cursor: strings.TrimSpace(opts.Cursor), ETag: resp.etag, NotModified: resp.notModified, Quota: resp.quota}
	if resp.notModified {
		return page, nil
	}
	var data UnitsPageData
	if err := decodeData(resp.body, &data); err != nil {
		return nil, err
	}
	page.Data = &data
	return page, nil
}

func (c *Client) Units(ctx context.Context, refcat14 string, opts UnitsOptions) (*UnitsResult, error) {
	known := map[string]UnitsPage{}
	if opts.Previous != nil {
		for _, p := range opts.Previous.Pages {
			known[p.Cursor] = p
		}
	}
	var pages []UnitsPage
	cursor := ""
	for count := 0; ; count++ {
		if count >= MaxUnitPages {
			return nil, fmt.Errorf("catastrogps: stopped after %d pages", MaxUnitPages)
		}
		before, seen := known[cursor]
		pageOpts := UnitsPageOptions{Country: opts.Country, Cursor: cursor}
		if seen {
			pageOpts.IfNoneMatch = before.ETag
		}
		page, err := c.UnitsPage(ctx, refcat14, pageOpts)
		if err != nil {
			return nil, err
		}
		if page.NotModified {
			if !seen || before.Data == nil {
				return nil, ErrUnexpectedNotModified
			}
			page.Data = before.Data
		}
		pages = append(pages, *page)
		if !page.Data.Truncated || page.Data.NextCursor == "" {
			break
		}
		cursor = page.Data.NextCursor
	}
	return mergeUnitPages(pages, opts.Previous), nil
}

func mergeUnitPages(pages []UnitsPage, previous *UnitsResult) *UnitsResult {
	first := pages[0].Data
	last := pages[len(pages)-1].Data
	result := &UnitsResult{
		Reference:     first.Reference,
		Address:       first.Address,
		PostalCode:    first.PostalCode,
		Municipality:  first.Municipality,
		Region:        first.Region,
		MainUse:       first.MainUse,
		YearBuilt:     first.YearBuilt,
		DataSource:    first.DataSource,
		DataDate:      first.DataDate,
		Attribution:   first.Attribution,
		Units:         []Unit{},
		Constructions: []Construction{},
		Pages:         pages,
	}
	allUnchanged := true
	for _, p := range pages {
		result.Units = append(result.Units, p.Data.Units...)
		result.Constructions = append(result.Constructions, p.Data.Constructions...)
		allUnchanged = allUnchanged && p.NotModified
	}
	result.PropertyUnitCount = last.PropertyUnitCount
	if result.PropertyUnitCount == 0 {
		result.PropertyUnitCount = len(result.Units)
	}
	result.Changed = !(allUnchanged && previous != nil && len(previous.Pages) == len(pages))
	return result
}
