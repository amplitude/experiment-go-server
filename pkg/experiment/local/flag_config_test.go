package local

import (
	"testing"

	"github.com/amplitude/experiment-go-server/internal/evaluation"
	"github.com/stretchr/testify/assert"
)

func idSet(ids ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}

func cohortCondition(selector []string, op string, cohortIDs ...string) *evaluation.Condition {
	return &evaluation.Condition{Selector: selector, Op: op, Values: cohortIDs}
}

var (
	userCohortSelector = []string{"context", "user", "cohort_ids"}
	orgCohortSelector  = []string{"context", "groups", "org", "cohort_ids"}
)

func TestGetAllCohortIDsFromFlag(t *testing.T) {
	expected := map[string]map[string]struct{}{
		"flag-1": idSet("cohort1", "cohort2"),
		"flag-2": idSet("cohort3", "cohort4", "cohort5", "cohort6"),
		"flag-3": idSet("cohort7", "cohort8"),
	}
	for _, flag := range getTestFlags() {
		assert.Equal(t, expected[flag.Key], getAllCohortIDsFromFlag(flag), flag.Key)
	}
}

func TestGetGroupedCohortIDsFromFlag(t *testing.T) {
	expected := map[string]map[string]map[string]struct{}{
		"flag-1": {"User": idSet("cohort1", "cohort2")},
		"flag-2": {"User": idSet("cohort3", "cohort4", "cohort5", "cohort6")},
		"flag-3": {"group_name": idSet("cohort7", "cohort8")},
	}
	for _, flag := range getTestFlags() {
		assert.Equal(t, expected[flag.Key], getGroupedCohortIDsFromFlag(flag), flag.Key)
	}
}

func TestGetAllCohortIDsFromFlags(t *testing.T) {
	assert.Equal(t,
		idSet("cohort1", "cohort2", "cohort3", "cohort4", "cohort5", "cohort6", "cohort7", "cohort8"),
		getAllCohortIDsFromFlags(getTestFlags()))
}

func TestGetGroupedCohortIDsFromFlags(t *testing.T) {
	assert.Equal(t,
		map[string]map[string]struct{}{
			"User":       idSet("cohort1", "cohort2", "cohort3", "cohort4", "cohort5", "cohort6"),
			"group_name": idSet("cohort7", "cohort8"),
		},
		getGroupedCohortIDsFromFlags(getTestFlags()))
}

func TestGetGroupedCohortConditionIDsKeepsEveryConditionInASegment(t *testing.T) {
	tests := []struct {
		name       string
		conditions [][]*evaluation.Condition
		expected   map[string]map[string]struct{}
	}{
		{
			name: "AND of inclusion and exclusion",
			conditions: [][]*evaluation.Condition{{
				cohortCondition(userCohortSelector, "set contains any", "cohort-x"),
				cohortCondition(userCohortSelector, "set does not contain any", "cohort-y"),
			}},
			expected: map[string]map[string]struct{}{"User": idSet("cohort-x", "cohort-y")},
		},
		{
			name: "OR across condition lists",
			conditions: [][]*evaluation.Condition{
				{cohortCondition(userCohortSelector, "set contains any", "cohort-x")},
				{cohortCondition(userCohortSelector, "set contains any", "cohort-y", "cohort-z")},
			},
			expected: map[string]map[string]struct{}{"User": idSet("cohort-x", "cohort-y", "cohort-z")},
		},
		{
			name: "cohort condition after a non-cohort condition",
			conditions: [][]*evaluation.Condition{{
				{Selector: []string{"context", "user", "country"}, Op: "is", Values: []string{"US"}},
				cohortCondition(userCohortSelector, "set contains any", "cohort-x"),
			}},
			expected: map[string]map[string]struct{}{"User": idSet("cohort-x")},
		},
		{
			name: "user and group cohorts in the same segment",
			conditions: [][]*evaluation.Condition{{
				cohortCondition(userCohortSelector, "set contains any", "cohort-x"),
				cohortCondition(orgCohortSelector, "set contains any", "cohort-org-1"),
				cohortCondition(orgCohortSelector, "set does not contain any", "cohort-org-2"),
				cohortCondition(userCohortSelector, "set does not contain any", "cohort-y"),
			}},
			expected: map[string]map[string]struct{}{
				"User": idSet("cohort-x", "cohort-y"),
				"org":  idSet("cohort-org-1", "cohort-org-2"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segment := &evaluation.Segment{Conditions: tt.conditions, Variant: "on"}
			assert.Equal(t, tt.expected, getGroupedCohortConditionIDs(segment))

			flag := &evaluation.Flag{Key: "flag", Segments: []*evaluation.Segment{segment}}
			assert.Equal(t, tt.expected, getGroupedCohortIDsFromFlag(flag))

			all := make(map[string]struct{})
			for _, ids := range tt.expected {
				for id := range ids {
					all[id] = struct{}{}
				}
			}
			assert.Equal(t, all, getAllCohortIDsFromFlag(flag))
		})
	}
}

func getTestFlags() []*evaluation.Flag {
	return []*evaluation.Flag{
		{
			Key: "flag-1",
			Metadata: map[string]interface{}{
				"deployed":       true,
				"evaluationMode": "local",
				"flagType":       "release",
				"flagVersion":    1,
			},
			Segments: []*evaluation.Segment{
				{
					Conditions: [][]*evaluation.Condition{
						{
							{
								Op:       "set contains any",
								Selector: []string{"context", "user", "cohort_ids"},
								Values:   []string{"cohort1", "cohort2"},
							},
						},
					},
					Metadata: map[string]interface{}{
						"segmentName": "Segment A",
					},
					Variant: "on",
				},
				{
					Metadata: map[string]interface{}{
						"segmentName": "All Other Users",
					},
					Variant: "off",
				},
			},
			Variants: map[string]*evaluation.Variant{
				"off": {
					Key: "off",
					Metadata: map[string]interface{}{
						"default": true,
					},
				},
				"on": {
					Key:   "on",
					Value: "on",
				},
			},
		},
		{
			Key: "flag-2",
			Metadata: map[string]interface{}{
				"deployed":       true,
				"evaluationMode": "local",
				"flagType":       "release",
				"flagVersion":    2,
			},
			Segments: []*evaluation.Segment{
				{
					Conditions: [][]*evaluation.Condition{
						{
							{
								Op:       "set contains any",
								Selector: []string{"context", "user", "cohort_ids"},
								Values:   []string{"cohort3", "cohort4", "cohort5", "cohort6"},
							},
						},
					},
					Metadata: map[string]interface{}{
						"segmentName": "Segment B",
					},
					Variant: "on",
				},
				{
					Metadata: map[string]interface{}{
						"segmentName": "All Other Users",
					},
					Variant: "off",
				},
			},
			Variants: map[string]*evaluation.Variant{
				"off": {
					Key: "off",
					Metadata: map[string]interface{}{
						"default": true,
					},
				},
				"on": {
					Key:   "on",
					Value: "on",
				},
			},
		},
		{
			Key: "flag-3",
			Metadata: map[string]interface{}{
				"deployed":       true,
				"evaluationMode": "local",
				"flagType":       "release",
				"flagVersion":    3,
			},
			Segments: []*evaluation.Segment{
				{
					Conditions: [][]*evaluation.Condition{
						{
							{
								Op:       "set contains any",
								Selector: []string{"context", "groups", "group_name", "cohort_ids"},
								Values:   []string{"cohort7", "cohort8"},
							},
						},
					},
					Metadata: map[string]interface{}{
						"segmentName": "Segment C",
					},
					Variant: "on",
				},
				{
					Metadata: map[string]interface{}{
						"segmentName": "All Other Groups",
					},
					Variant: "off",
				},
			},
			Variants: map[string]*evaluation.Variant{
				"off": {
					Key: "off",
					Metadata: map[string]interface{}{
						"default": true,
					},
				},
				"on": {
					Key:   "on",
					Value: "on",
				},
			},
		},
	}
}
