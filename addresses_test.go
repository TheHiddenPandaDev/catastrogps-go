package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const (
	granVia        = "Calle Gran Vía 31, Madrid"
	damrak         = "Damrak 1, Amsterdam"
	noExactAddress = "No parcel was found at this exact address. Not charged."
)

func closestAddresses() []any {
	return []any{map[string]any{"reference": "9872024VH5797S", "country": "ES", "address": "CALLE GLORIA 49",
		"number": 49, "confidence": 0.6, "municipalityMatches": true}}
}

func TestTheRisksComeWithTheParcelThatWasFoundAndItsOfficialAddress(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, ok(map[string]any{"reference": "9872023VH5797S", "country": "ES",
			"address": "CALLE GLORIA 51", "layer": "risks", "attribution": ReportLayerAttribution,
			"items": []any{map[string]any{"key": "heat", "level": "high", "summary": "Very hot days."}}}))
	})
	found := must[ReportLayer](t)(api.client(t).SearchRisks(context.Background(), "Calle Gloria 51", "ES"))
	if found.Reference != "9872023VH5797S" || found.Address != "CALLE GLORIA 51" || found.Items[0].Level != "high" {
		t.Fatalf("risks %+v", found)
	}
}

func TestAMissingNumberBringsTheClosestAddresses(t *testing.T) {
	for name, tc := range map[string]struct {
		details any
		want    []string
	}{
		"with some":       {map[string]any{"similarAddresses": closestAddresses()}, []string{"CALLE GLORIA 49"}},
		"with none":       {map[string]any{"similarAddresses": []any{}}, nil},
		"without details": {nil, nil},
	} {
		api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
			writeJSON(w, http.StatusNotFound, fail("NOT_FOUND", noExactAddress, tc.details))
		})
		err := errorOf(api.client(t).SearchRisks(context.Background(), "Calle Gloria 510", ""))
		var apiErr *APIError
		if !errors.Is(err, ErrNotFound) || !errors.As(err, &apiErr) || apiErr.Message != noExactAddress {
			t.Fatalf("%s: %v", name, err)
		}
		var got []string
		for _, closest := range apiErr.SimilarAddresses() {
			got = append(got, closest.Address)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestACountryWithoutAddressSearchIsNotCovered(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusUnprocessableEntity, fail("CNV_COVERAGE", "Not charged.", nil))
	})
	err := errorOf(api.client(t).SearchRisks(context.Background(), "Storgatan 1", "SE"))
	if !errors.Is(err, ErrCoverage) {
		t.Fatalf("error %v", err)
	}
}

func TestThe23CountriesWithAddressSearchAppearOnceEach(t *testing.T) {
	seen := map[string]bool{}
	for _, country := range ExactAddressCountryCodes {
		seen[country] = true
	}
	if len(seen) != 23 || len(ExactAddressCountryCodes) != 23 {
		t.Fatalf("%d countries in %v", len(seen), ExactAddressCountryCodes)
	}
}

func TestABatchTakesAddressesNextToReferences(t *testing.T) {
	api := newFakeAPI(t, accepted)
	must[Batch](t)(api.client(t).SubmitBatch(context.Background(), BatchRequest{
		References: []string{"46250A01200034"},
		DetailedReferences: []BatchReference{
			{Address: " " + granVia + " ", Country: "ES"},
			{Address: damrak, Country: "NL", Days: Day("2025-07-03")},
			{Address: "  ", Country: "ES"},
			{Reference: "A", Address: granVia},
		},
	}))
	want := []any{
		"46250A01200034",
		map[string]any{"address": granVia, "country": "ES"},
		map[string]any{"address": damrak, "country": "NL", "date": "2025-07-03"},
		map[string]any{"reference": "A"},
	}
	if got := api.last().Body["references"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %v\nwant %v", got, want)
	}
}

func TestAnAddressNeedsItsCountry(t *testing.T) {
	addresses := []BatchReference{{Address: granVia, Country: "ES"}, {Address: damrak}}
	api := newFakeAPI(t, accepted)
	err := errorOf(api.client(t).SubmitBatch(context.Background(), BatchRequest{DetailedReferences: addresses}))
	if err == nil || !strings.Contains(err.Error(), "an address needs its country") || api.count() != 0 {
		t.Fatalf("%v after %d requests", err, api.count())
	}
	must[Batch](t)(api.client(t).SubmitBatch(context.Background(),
		BatchRequest{DetailedReferences: addresses, Country: "NL"}))
	if api.count() != 1 || api.last().Body["country"] != "NL" {
		t.Fatalf("%d requests, body %v", api.count(), api.last().Body)
	}
}

func TestEachRowBringsItsOfficialAddressOrTheClosestOnes(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, ok(batchAnswer(map[string]any{"results": []any{
			map[string]any{"index": 0, "reference": "R", "address": granVia, "matchedAddress": "CL GRAN VIA 31",
				"status": "ok", "units": 2},
			map[string]any{"index": 1, "reference": "", "address": "Calle Gloria 510", "status": "not_found",
				"units": 0, "similarAddresses": closestAddresses()},
		}})))
	})
	batch := must[Batch](t)(api.client(t).GetBatch(context.Background(), "b1"))
	found, missing := batch.Results[0], batch.Results[1]
	if found.Address != granVia || found.MatchedAddress != "CL GRAN VIA 31" {
		t.Errorf("found %+v", found)
	}
	want := []SimilarAddress{{Reference: "9872024VH5797S", Address: "CALLE GLORIA 49"}}
	if !reflect.DeepEqual(missing.SimilarAddresses, want) {
		t.Errorf("missing %+v", missing)
	}
}
