package catastrogps

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	producer = "Scierie de l'Exemple"
	place    = "Les Pins"
)

func batchAnswer(changes map[string]any) map[string]any {
	answer := map[string]any{"id": "b1", "status": "completed", "layers": []string{"weather"}, "referenceCount": 3,
		"unitsCharged": 3, "results": []any{}}
	for key, value := range changes {
		answer[key] = value
	}
	return answer
}

func batchResults(indexes ...int) []any {
	results := []any{}
	for _, index := range indexes {
		results = append(results, map[string]any{"index": index, "reference": "R", "status": "ok", "units": 1})
	}
	return results
}

func accepted(w http.ResponseWriter, r *http.Request, n int) {
	writeJSON(w, http.StatusAccepted, ok(batchAnswer(map[string]any{"status": "pending"})))
}

func resultIndexes(batch *Batch) []int {
	indexes := []int{}
	for _, result := range batch.Results {
		indexes = append(indexes, result.Index)
	}
	return indexes
}

func TestTextsAndReferencesWithDetailsGoTogether(t *testing.T) {
	api := newFakeAPI(t, accepted)
	batch := must[Batch](t)(api.client(t).SubmitBatch(context.Background(), BatchRequest{
		References: []string{" 12050102300744 "},
		DetailedReferences: []BatchReference{
			{Reference: " 33529000CO0004 ", Country: "FR", ProducerName: producer, ProductionPlace: place},
			{Reference: "9872023VH5797S", Days: Period("2025-07-01", "2025-07-03")},
			{Reference: " "},
		},
		Layers: []string{LayerWeather, LayerEUDR}, Country: "DE", Days: Day("2025-07-03"),
	}))
	req := api.last()
	want := map[string]any{
		"references": []any{
			"12050102300744",
			map[string]any{"reference": "33529000CO0004", "country": "FR", "producerName": producer,
				"productionPlace": place},
			map[string]any{"reference": "9872023VH5797S", "from": "2025-07-01", "to": "2025-07-03"},
		},
		"layers": []any{"weather", "eudr"}, "country": "DE", "date": "2025-07-03",
	}
	if req.Method != http.MethodPost || req.Path != "/v1/batch" || !reflect.DeepEqual(req.Body, want) {
		t.Fatalf("%s %s\n got %v\nwant %v", req.Method, req.Path, req.Body, want)
	}
	if batch.Finished() || batch.ID != "b1" {
		t.Fatalf("batch %+v", batch)
	}
}

func TestThePeriodOfTheWholeBatchAndTheSeventeenLayers(t *testing.T) {
	api := newFakeAPI(t, accepted)
	must[Batch](t)(api.client(t).SubmitBatch(context.Background(), BatchRequest{References: []string{"A"},
		Layers: BatchLayers, Days: Period("2025-07-01", "2025-07-03")}))
	body := api.last().Body
	_, hasDate := body["date"]
	if body["from"] != "2025-07-01" || body["to"] != "2025-07-03" || hasDate {
		t.Fatalf("body %v", body)
	}
	if layers, _ := body["layers"].([]any); len(layers) != 17 {
		t.Fatalf("%d layers", len(layers))
	}
}

func TestTheWeatherLayerNeedsADayForEveryReference(t *testing.T) {
	dated := []BatchReference{{Reference: "A", Days: Day("2025-07-03")}}
	both := append(dated, BatchReference{Reference: "B", Days: Period("2025-07-01", "2025-07-02")})
	texts, weather := []string{"C"}, []string{LayerWeather}
	for name, tc := range map[string]struct {
		request BatchRequest
		works   bool
	}{
		"a day in each":      {BatchRequest{DetailedReferences: both, Layers: weather}, true},
		"a day for all":      {BatchRequest{References: texts, Layers: weather, Days: Day("2025-07-03")}, true},
		"no day":             {BatchRequest{References: texts, Layers: weather}, false},
		"one without a day":  {BatchRequest{References: texts, DetailedReferences: dated, Layers: weather}, false},
		"half a period":      {BatchRequest{References: texts, Layers: weather, Days: Days{From: "2025-07-01"}}, false},
		"no day, not needed": {BatchRequest{References: texts, Layers: []string{LayerEUDR}}, true},
	} {
		api := newFakeAPI(t, accepted)
		err := errorOf(api.client(t).SubmitBatch(context.Background(), tc.request))
		if tc.works && (err != nil || api.count() != 1) {
			t.Errorf("%s: %v", name, err)
		}
		if !tc.works && (err == nil || !strings.Contains(err.Error(), "weather needs a day") || api.count() != 0) {
			t.Errorf("%s: %v after %d requests", name, err, api.count())
		}
	}
}

func TestSubmitReturnsTheSentenceOfTheAPI(t *testing.T) {
	for _, tc := range []struct {
		status        int
		code, message string
		target        error
	}{
		{http.StatusBadRequest, "BAT_021", "weather needs a day", ErrValidation},
		{http.StatusForbidden, "BAT_016", "The key has no organisation", ErrForbidden},
		{http.StatusTooManyRequests, "BAT_015", "The batch needs 5000 units", ErrPlanLimit},
	} {
		api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
			writeJSON(w, tc.status, fail(tc.code, tc.message, nil))
		})
		err := errorOf(api.client(t).SubmitBatch(context.Background(), BatchRequest{References: []string{"A"}}))
		if !errors.Is(err, tc.target) || !strings.Contains(err.Error(), tc.message) || api.count() != 1 {
			t.Errorf("%s: %v after %d requests", tc.code, err, api.count())
		}
	}
}

func TestABatchTellsWhatItReturnedAndWhatItFound(t *testing.T) {
	c := answering(t, `{"id": "b1", "status": "completed", "layers": ["grid", "eudr"], "referenceCount": 1,
		"processed": 1, "succeeded": 1, "unitsCharged": 6, "unitsReturned": 1,
		"summary": {"eudr": {"signal": {"tree_loss_detected": 1}}},
		"results": [{"index": 0, "reference": "33529000CO0004", "status": "ok", "units": 5,
			"layers": {"eudr": {"areaHa": 22.4695, "forest": {"signal": "tree_loss_detected"}}},
			"layerErrors": {"grid": "GRD_500"}}]}`)
	batch := must[Batch](t)(c.GetBatch(context.Background(), "b1"))
	var plot EUDRPlot
	if err := json.Unmarshal(batch.Results[0].Layers[LayerEUDR], &plot); err != nil {
		t.Fatal(err)
	}
	check(t, map[string]bool{
		"units returned": *batch.UnitsReturned == 1 && *batch.Results[0].Units == 5,
		"summary":        batch.Summary[LayerEUDR]["signal"]["tree_loss_detected"] == 1,
		"layer":          plot.AreaHa == 22.4695 && plot.Forest.Signal == "tree_loss_detected",
		"layer error":    batch.Results[0].LayerErrors[LayerGrid] == "GRD_500",
	})
}

func TestTheResultsAreWalkedPageByPage(t *testing.T) {
	api := newFakeAPI(t, answerInOrder(
		batchAnswer(map[string]any{"results": batchResults(0, 1), "nextCursor": "2"}),
		batchAnswer(map[string]any{"results": batchResults(2)}),
	))
	var walked []int
	pages := api.client(t).BatchPages("b1", BatchPageOptions{Limit: 2})
	for pages.Next(context.Background()) {
		walked = append(walked, resultIndexes(pages.Page())...)
	}
	if pages.Err() != nil || !reflect.DeepEqual(walked, []int{0, 1, 2}) {
		t.Fatalf("results %v, err %v", walked, pages.Err())
	}
}

func TestWaitGivesEveryResultWhateverTheNumberOfPages(t *testing.T) {
	api := newFakeAPI(t, answerInOrder(
		batchAnswer(map[string]any{"status": "processing"}),
		batchAnswer(map[string]any{"results": batchResults(0), "nextCursor": "1"}),
		batchAnswer(map[string]any{"results": batchResults(0), "nextCursor": "1", "unitsReturned": 1}),
		batchAnswer(map[string]any{"results": batchResults(1), "nextCursor": "2"}),
		batchAnswer(map[string]any{"results": batchResults(2)}),
	))
	batch := must[Batch](t)(api.client(t).WaitBatch(context.Background(), "b1", time.Millisecond))
	if !reflect.DeepEqual(resultIndexes(batch), []int{0, 1, 2}) || batch.NextCursor != "" || *batch.UnitsReturned != 1 {
		t.Fatalf("batch %+v", batch)
	}
	for i, want := range []map[string]string{params("limit", "1"), params("limit", "1"), params(),
		params("cursor", "1"), params("cursor", "2")} {
		if got := api.query(i); !reflect.DeepEqual(got, want) {
			t.Fatalf("query %d: got %v, want %v", i, got, want)
		}
	}
}

func TestWaitDoesNotAskAgainWhenOnePageHoldsTheWholeBatch(t *testing.T) {
	api := newFakeAPI(t, answerInOrder(batchAnswer(map[string]any{"results": batchResults(0)})))
	batch := must[Batch](t)(api.client(t).WaitBatch(context.Background(), "b1", time.Millisecond))
	if len(batch.Results) != 1 || api.count() != 1 {
		t.Fatalf("%d results after %d requests", len(batch.Results), api.count())
	}
}

func TestWaitDoesNotHideAPageThatFails(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 4 {
			writeJSON(w, http.StatusNotFound, fail("BAT_017", "There is no batch with that identifier", nil))
			return
		}
		writeJSON(w, http.StatusOK, ok(batchAnswer(map[string]any{"results": batchResults(n), "nextCursor": "1"})))
	})
	batch, err := api.client(t).WaitBatch(context.Background(), "b1", time.Millisecond)
	if batch != nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("batch %+v, err %v", batch, err)
	}
}
