package local

import (
	"testing"

	"github.com/amplitude/experiment-go-server/internal/evaluation"
	"github.com/amplitude/experiment-go-server/pkg/experiment"
	"github.com/amplitude/experiment-go-server/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func multiCohortCondition(groupType, cohortID, op string) *evaluation.Condition {
	selector := []string{"context", "user", "cohort_ids"}
	if groupType != userGroupType {
		selector = []string{"context", "groups", groupType, "cohort_ids"}
	}
	return &evaluation.Condition{Selector: selector, Op: op, Values: []string{cohortID}}
}

func TestEvaluateV2MultipleCohortConditions(t *testing.T) {
	tests := []struct {
		name        string
		or          bool
		negated     bool
		memberOfB   bool
		wantVariant string
	}{
		{name: "positive AND", memberOfB: true, wantVariant: "on"},
		{name: "positive OR", or: true, wantVariant: "on"},
		{name: "negated AND", negated: true, wantVariant: "off"},
	}

	for _, groupType := range []string{userGroupType, "org"} {
		for _, test := range tests {
			t.Run(groupType+"/"+test.name, func(t *testing.T) {
				op := "set contains any"
				if test.negated {
					op = "set does not contain any"
				}
				conditions := [][]*evaluation.Condition{
					{
						multiCohortCondition(groupType, "cohort-a", op),
						multiCohortCondition(groupType, "cohort-b", op),
					},
				}
				if test.or {
					conditions = [][]*evaluation.Condition{{conditions[0][0]}, {conditions[0][1]}}
				}
				flagStorage := newInMemoryFlagConfigStorage()
				flagStorage.putFlagConfig(&evaluation.Flag{
					Key: "flag",
					Variants: map[string]*evaluation.Variant{
						"on":  {Key: "on", Value: "on"},
						"off": {Key: "off", Value: "off"},
					},
					Segments: []*evaluation.Segment{
						{Conditions: conditions, Variant: "on"},
						{Variant: "off"},
					},
				})

				memberID := "member"
				cohorts := newInMemoryCohortStorage()
				cohorts.putCohort(&Cohort{Id: "cohort-a", GroupType: groupType, MemberIds: []string{memberID}})
				membersB := []string{}
				if test.memberOfB {
					membersB = []string{memberID}
				}
				cohorts.putCohort(&Cohort{Id: "cohort-b", GroupType: groupType, MemberIds: membersB})

				log := logger.New(logger.Error, logger.NewDefault())
				client := &Client{
					log:               log,
					config:            &Config{},
					engine:            evaluation.NewEngine(log),
					cohortStorage:     cohorts,
					flagConfigStorage: flagStorage,
				}
				user := &experiment.User{UserId: memberID}
				if groupType != userGroupType {
					user.Groups = map[string][]string{groupType: {memberID}}
				}
				variants, err := client.EvaluateV2(user, []string{"flag"})
				require.NoError(t, err)
				assert.Equal(t, test.wantVariant, variants["flag"].Key)
			})
		}
	}
}

func TestMultipleCohortConditionsRetainAllIDs(t *testing.T) {
	segment := &evaluation.Segment{Conditions: [][]*evaluation.Condition{
		{multiCohortCondition(userGroupType, "user-a", "set contains any")},
		{multiCohortCondition(userGroupType, "user-b", "set contains any")},
		{multiCohortCondition("org", "org-a", "set contains any")},
		{multiCohortCondition("org", "org-b", "set contains any")},
	}}
	wantGrouped := map[string]map[string]struct{}{
		userGroupType: {"user-a": {}, "user-b": {}},
		"org":         {"org-a": {}, "org-b": {}},
	}
	assert.Equal(t, wantGrouped, getGroupedCohortConditionIDs(segment))
	assert.Equal(t, map[string]struct{}{
		"user-a": {}, "user-b": {}, "org-a": {}, "org-b": {},
	}, getAllCohortIDsFromFlag(&evaluation.Flag{Segments: []*evaluation.Segment{segment}}))
}
