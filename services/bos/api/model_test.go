package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLifecycleRuleTypeMarshalJSON_OmitsEmptyNestedStructs(t *testing.T) {
	args := struct {
		Rules []*LifecycleRuleType `json:"rule"`
	}{
		Rules: []*LifecycleRuleType{
			{
				Id:       "expire-14d",
				Status:   "enabled",
				Resource: []string{"example-bucket/*"},
				Condition: LifecycleConditionType{
					Time: LifecycleConditionTimeType{
						DateGreaterThan: "$(lastModified)+P14D",
					},
				},
				Action: LifecycleActionType{
					Name: "DeleteObject",
				},
			},
		},
	}

	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	got := string(raw)

	if strings.Contains(got, `"objectSize"`) {
		t.Errorf("expected empty objectSize to be omitted, got: %s", got)
	}
	if strings.Contains(got, `"not"`) {
		t.Errorf("expected empty not to be omitted, got: %s", got)
	}

	expected := `{"rule":[{"id":"expire-14d","status":"enabled","resource":["example-bucket/*"],"condition":{"time":{"dateGreaterThan":"$(lastModified)+P14D"}},"action":{"name":"DeleteObject"}}]}`
	if got != expected {
		t.Errorf("unexpected JSON payload:\n got: %s\nwant: %s", got, expected)
	}
}

func TestLifecycleRuleTypeMarshalJSON_PreservesPopulatedFieldsAndRoundTrips(t *testing.T) {
	orig := PutBucketLifecycleArgs{
		Rule: []LifecycleRuleType{
			{
				Id:       "transition-large",
				Status:   "enabled",
				Resource: []string{"example-bucket/archive/*"},
				Condition: LifecycleConditionType{
					Time: LifecycleConditionTimeType{
						DateGreaterThan: "$(lastModified)+P30D",
					},
					ObjectSize: LifecycleObjectSizeType{
						MinSize: 1024,
						MaxSize: 1048576,
					},
					Tag: map[string]string{"tier": "cold"},
				},
				Action: LifecycleActionType{
					Name:         "Transition",
					StorageClass: "COLD",
				},
				ExpiredObjectDeleteMarker: "true",
				Not: lifecycleNotRule{
					Resource: "example-bucket/archive/keep/*",
					Tag:      map[string]string{"keep": "yes"},
				},
			},
		},
	}

	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var decoded GetBucketLifecycleResult
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if len(decoded.Rule) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(decoded.Rule))
	}
	r := decoded.Rule[0]
	if r.Condition.ObjectSize.MinSize != 1024 || r.Condition.ObjectSize.MaxSize != 1048576 {
		t.Errorf("unexpected ObjectSize after round-trip: %+v", r.Condition.ObjectSize)
	}
	if r.Condition.Tag["tier"] != "cold" {
		t.Errorf("unexpected Condition.Tag after round-trip: %+v", r.Condition.Tag)
	}
	if r.Not.Resource != "example-bucket/archive/keep/*" || r.Not.Tag["keep"] != "yes" {
		t.Errorf("unexpected Not after round-trip: %+v", r.Not)
	}
	if r.Action.StorageClass != "COLD" || r.ExpiredObjectDeleteMarker != "true" {
		t.Errorf("unexpected Action/ExpiredObjectDeleteMarker: %+v / %q", r.Action, r.ExpiredObjectDeleteMarker)
	}
}

func TestLifecycleConditionTypeMarshalJSON_OmitsEmptyTime(t *testing.T) {
	cond := LifecycleConditionType{
		ObjectSize: LifecycleObjectSizeType{MinSize: 4096},
	}
	raw, err := json.Marshal(cond)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	got := string(raw)
	if strings.Contains(got, `"time"`) {
		t.Errorf("expected empty time to be omitted, got: %s", got)
	}
	expected := `{"objectSize":{"minSize":4096}}`
	if got != expected {
		t.Errorf("unexpected JSON:\n got: %s\nwant: %s", got, expected)
	}
}
