package formatter

import (
	"reflect"
	"testing"
)

func TestOrderedKeys(t *testing.T) {
	timeOff := map[string]interface{}{
		"id": "1", "company_id": "2", "user_id": "3", "user_name": "Dana Reyes", "status": "Approved",
		"start_date": "2026-11-05", "end_date": "2026-11-19", "partial_day": false, "comments": nil,
		"alternates": []interface{}{map[string]interface{}{"id": "4"}}, "division_ids": []interface{}{},
		"created_at": "2026-10-18T17:05:22Z", "updated_at": "2026-10-21T16:40:03Z",
	}
	want := []string{
		"id", "status", "user_name", "start_date", "end_date", "comments", "partial_day",
		"company_id", "created_at", "updated_at", "user_id", "alternates", "division_ids",
	}

	// Go randomizes map iteration, so one pass could match by luck.
	for i := 0; i < 50; i++ {
		if got := orderedKeys(timeOff, nil); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d: got %v, want %v", i, got, want)
		}
	}
}

func TestOrderedKeysTreatsFieldAsNestedWhenAnyRowNestsIt(t *testing.T) {
	first := map[string]interface{}{"id": 1.0, "assigned": nil, "notes": "x"}
	second := map[string]interface{}{"id": 2.0, "assigned": map[string]interface{}{"id": 9.0}, "notes": "y"}

	got := orderedKeys(first, []interface{}{first, second})
	if want := []string{"id", "notes", "assigned"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
