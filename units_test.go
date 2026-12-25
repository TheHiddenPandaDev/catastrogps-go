package catastrogps

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func unitsPage(ref string, units []string, next string, total int) map[string]any {
	list := make([]map[string]any, 0, len(units))
	for _, u := range units {
		list = append(list, map[string]any{"reference": u, "use": "Residencial", "area": 80, "ownershipShare": 2.5})
	}
	page := map[string]any{
		"reference": ref, "address": "CL MAYOR 1", "municipality": "MADRID", "unitCount": len(units),
		"propertyUnitCount": total, "units": list, "truncated": next != "", "dataSource": "clone",
		"dataDate": "2026-09-01", "attribution": "Dirección General del Catastro",
		"constructions": []map[string]any{{"use": "Almacén", "area": 10}},
	}
	if next != "" {
		page["nextCursor"] = next
	}
	return page
}

func paginatedAPI(t *testing.T, changedSecond bool) *fakeAPI {
	return newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		cursor := r.URL.Query().Get("cursor")
		etag := fmt.Sprintf(`"p-%s"`, cursor)
		if cursor == "U2" && changedSecond {
			etag = `"p-U2-new"`
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Quota-Remaining", "100")
		w.Header().Set("X-Quota-Finca-Cap", "50")
		w.Header().Set("X-Quota-Finca-Cap-Used", "3")
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		switch cursor {
		case "":
			writeJSON(w, 200, ok(unitsPage("0745901TG4304N", []string{"U1", "U2"}, "U2", 3)))
		case "U2":
			writeJSON(w, 200, ok(unitsPage("0745901TG4304N", []string{"U3"}, "", 3)))
		}
	})
}

func TestUnitsFollowsCursorAndReusesPages(t *testing.T) {
	api := paginatedAPI(t, false)
	c := api.client(t)
	first, err := c.Units(context.Background(), "0745901TG4304N", UnitsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Units) != 3 || first.PropertyUnitCount != 3 || len(first.Pages) != 2 || !first.Changed || len(first.Constructions) != 2 {
		t.Fatalf("first import: %+v", first)
	}
	if first.DataSource != "clone" || first.Attribution == "" || first.Municipality != "MADRID" || first.Units[0].OwnershipShare == nil || *first.Units[0].OwnershipShare != 2.5 {
		t.Fatalf("metadata: %+v", first)
	}
	if first.Pages[0].Quota.FincaCap.Used != 3 || first.Pages[1].Cursor != "U2" {
		t.Fatalf("pages: %+v", first.Pages)
	}
	again, err := c.Units(context.Background(), "0745901TG4304N", UnitsOptions{Previous: first})
	if err != nil {
		t.Fatal(err)
	}
	if again.Changed || len(again.Units) != 3 || !again.Pages[0].NotModified || !again.Pages[1].NotModified {
		t.Fatalf("re-import: %+v", again)
	}
	if api.count() != 4 {
		t.Fatalf("calls: %d", api.count())
	}
}

func TestUnitsDetectsChange(t *testing.T) {
	first, err := paginatedAPI(t, false).client(t).Units(context.Background(), "0745901TG4304N", UnitsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	again, err := paginatedAPI(t, true).client(t).Units(context.Background(), "0745901TG4304N", UnitsOptions{Previous: first})
	if err != nil || !again.Changed || !again.Pages[0].NotModified || again.Pages[1].NotModified {
		t.Fatalf("change: %v %+v", err, again)
	}
}

func TestUnitsPageForalCountryAndCursor(t *testing.T) {
	api := newFakeAPI(t, echoData(unitsPage("020-3-657", []string{"N0714723L"}, "", 0)))
	page, err := api.client(t).UnitsPage(context.Background(), "N0714723L", UnitsPageOptions{Country: "pv", Cursor: " ABC123 "})
	if err != nil {
		t.Fatal(err)
	}
	q := api.last().Query
	if api.last().Path != "/v1/parcels/N0714723L/units" || q["country"][0] != "PV" || q["cursor"][0] != "ABC123" || page.Cursor != "ABC123" {
		t.Fatalf("request: %+v", api.last())
	}
	res, err := api.client(t).Units(context.Background(), "N0714723L", UnitsOptions{Country: "PV"})
	if err != nil || res.PropertyUnitCount != 1 {
		t.Fatalf("total fallback: %v %+v", err, res)
	}
}

func TestUnitsUnexpected304AndErrors(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.WriteHeader(http.StatusNotModified)
	})
	if _, err := api.client(t).Units(context.Background(), "R", UnitsOptions{}); !errors.Is(err, ErrUnexpectedNotModified) {
		t.Fatalf("want unexpected 304, got %v", err)
	}
	quota := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 429, fail("KEY_AUTH_004", "quota", nil))
	})
	if _, err := quota.client(t).Units(context.Background(), "R", UnitsOptions{}); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatal(err)
	}
	broken := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("nope"))
	})
	if _, err := broken.client(t).UnitsPage(context.Background(), "R", UnitsPageOptions{}); !errors.Is(err, ErrServer) {
		t.Fatal(err)
	}
}

func TestUnitsStopsAfterMaxPages(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, ok(unitsPage("R", []string{"U"}, fmt.Sprintf("C%d", n), 0)))
	})
	_, err := api.client(t).Units(context.Background(), "R", UnitsOptions{})
	if err == nil || api.count() != MaxUnitPages {
		t.Fatalf("want stop after %d pages, got %d (%v)", MaxUnitPages, api.count(), err)
	}
}
