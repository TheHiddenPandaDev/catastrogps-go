package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

type walker interface {
	Next(ctx context.Context) bool
	Err() error
}

type walkCase struct {
	name  string
	pages func(c *Client, cursor string) walker
	path  string
	query map[string]string
}

var walkCases = []walkCase{
	{"ParcelSalesPages", func(c *Client, cursor string) walker {
		return c.ParcelSalesPages("33529000CO0004", "FR", SalesFilters{Radius: 1000, Cursor: cursor})
	}, "/v1/parcels/33529000CO0004/sales", params("country", "FR", "radius", "1000")},
	{"ParcelBuildingPermitPages", func(c *Client, cursor string) walker {
		return c.ParcelBuildingPermitPages("34172000SE0104", "FR", PermitFilters{Cursor: cursor})
	}, "/v1/parcels/34172000SE0104/building-permits", params("country", "FR")},
	{"SearchBuildingPermitPages", func(c *Client, cursor string) walker {
		return c.SearchBuildingPermitPages(teste, PermitFilters{Cursor: cursor})
	}, "/v1/search/building-permits", params("country", "FR", "lat", "44.5487", "lng", "-1.1666")},
	{"SearchSalesPages", func(c *Client, cursor string) walker {
		return c.SearchSalesPages(teste, SalesFilters{Limit: 50, Cursor: cursor})
	}, "/v1/search/sales", params("country", "FR", "lat", "44.5487", "lng", "-1.1666", "limit", "50")},
	{"SearchParcelPages", func(c *Client, cursor string) walker {
		filters := ParcelFilters{Municipality: "Zaragoza", Dwellings: AtLeast(20)}
		return c.SearchParcelPages(ParcelSearch{ParcelFilters: filters, Cursor: cursor})
	}, "/v1/search/parcels", params("municipality", "Zaragoza", "minDwellings", "20")},
	{"SearchAreaPages", func(c *Client, cursor string) walker {
		return c.SearchAreaPages(AreaSearch{Country: "ES", BBox: &farmBox, Cursor: cursor})
	}, "/v1/search/area", params("country", "ES", "bbox", "-5.09,40.2,-5.08,40.21")},
	{"SearchFieldPages", func(c *Client, cursor string) walker {
		return c.SearchFieldPages(FieldSearch{Country: "BG", BBox: &farmBox, Cursor: cursor})
	}, "/v1/search/fields", params("country", "BG", "bbox", "-5.09,40.2,-5.08,40.21")},
	{"SearchCompanyPages", func(c *Client, cursor string) walker {
		return c.SearchCompanyPages(CompanySearch{Name: "commune teste buch", Cursor: cursor})
	}, "/v1/companies", params("name", "commune teste buch")},
	{"CompanyParcelPages", func(c *Client, cursor string) walker {
		return c.CompanyParcelPages("213305295", CompanyParcelFilters{Department: "33", Cursor: cursor})
	}, "/v1/companies/213305295/parcels", params("department", "33")},
	{"SearchCompanyParcelPages", func(c *Client, cursor string) walker {
		return c.SearchCompanyParcelPages(CompanyParcelSearch{Municipality: "33529", Cursor: cursor})
	}, "/v1/search/company-parcels", params("municipality", "33529")},
	{"GridSubstationPages", func(c *Client, cursor string) walker {
		return c.GridSubstationPages(SubstationSearch{Country: "ES", Region: "Zaragoza", Cursor: cursor})
	}, "/v1/grid/substations", params("country", "ES", "region", "Zaragoza")},
	{"BatchPages", func(c *Client, cursor string) walker {
		return c.BatchPages("b1", BatchPageOptions{Limit: 500, Cursor: cursor})
	}, "/v1/batch/b1", params("limit", "500")},
}

func withCursor(query map[string]string, cursor string) map[string]string {
	copied := map[string]string{"cursor": cursor}
	for key, value := range query {
		copied[key] = value
	}
	return copied
}

func TestPagesFollowTheCursorWithTheSameFilters(t *testing.T) {
	for _, tc := range walkCases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeAPI(t, answerInOrder(map[string]any{"nextCursor": "c2"}, map[string]any{"nextCursor": "c3"},
				map[string]any{}))
			walk := tc.pages(api.client(t), "")
			if api.count() != 0 {
				t.Fatal("a page was asked for before it was read")
			}
			pages := 0
			for walk.Next(context.Background()) {
				pages++
			}
			if walk.Err() != nil || pages != 3 || api.count() != 3 {
				t.Fatalf("%d pages, %d requests, err %v", pages, api.count(), walk.Err())
			}
			wanted := []map[string]string{tc.query, withCursor(tc.query, "c2"), withCursor(tc.query, "c3")}
			for i, query := range wanted {
				if got := api.query(i); !reflect.DeepEqual(got, query) {
					t.Fatalf("query %d\n got %v\nwant %v", i, got, query)
				}
			}
			if api.last().Path != tc.path || walk.Next(context.Background()) || api.count() != 3 {
				t.Fatalf("path %s, %d requests after the last page", api.last().Path, api.count())
			}
		})
	}
}

func TestPagesStartFromTheCursorTheyAreGiven(t *testing.T) {
	for _, tc := range walkCases {
		api := newFakeAPI(t, answerInOrder(map[string]any{}))
		if !tc.pages(api.client(t), "c9").Next(context.Background()) || api.query(0)["cursor"] != "c9" {
			t.Fatalf("%s: query %v", tc.name, api.query(0))
		}
	}
}

func TestThePageTheQuotaCutComesBeforeTheQuotaError(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			writeJSON(w, http.StatusOK, ok(map[string]any{"quotaCut": true, "unitsSpent": 5, "nextCursor": "c2"}))
			return
		}
		writeJSON(w, http.StatusTooManyRequests, fail("KEY_AUTH_004", "Quota used up", nil))
	})
	ctx := context.Background()
	pages := api.client(t).SearchParcelPages(ParcelSearch{ParcelFilters: ParcelFilters{Municipality: "Zaragoza"}})
	if !pages.Next(ctx) || !pages.Page().QuotaCut || pages.Page().UnitsSpent != 5 {
		t.Fatalf("first page %+v, err %v", pages.Page(), pages.Err())
	}
	if pages.Next(ctx) || !errors.Is(pages.Err(), ErrQuotaExceeded) {
		t.Fatalf("err %v", pages.Err())
	}
	if pages.Next(ctx) || api.count() != 2 {
		t.Fatalf("%d requests after the error", api.count())
	}
}

func TestAnEmptyPageWithANextOneDoesNotEndTheWalk(t *testing.T) {
	commune := map[string]any{"id": "213305295", "siren": "213305295", "name": "COMMUNE DE LA TESTE DE BUCH"}
	api := newFakeAPI(t, answerInOrder(
		map[string]any{"country": "FR", "items": []any{}, "count": 0, "nextCursor": "n1"},
		map[string]any{"country": "FR", "items": []any{commune}, "count": 1},
	))
	var names []string
	pages := api.client(t).SearchCompanyPages(CompanySearch{Name: "commune teste buch"})
	for pages.Next(context.Background()) {
		for _, company := range pages.Page().Items {
			names = append(names, company.Name)
		}
	}
	if pages.Err() != nil || len(names) != 1 || names[0] != "COMMUNE DE LA TESTE DE BUCH" {
		t.Fatalf("names %v, err %v", names, pages.Err())
	}
}
