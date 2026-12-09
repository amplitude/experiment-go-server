package local

import (
	"fmt"

	"github.com/amplitude/analytics-go/amplitude"
)

const dayMillis = 24 * 60 * 60 * 1000
const flagTypeMutualExclusionGroup = "mutual-exclusion-group"

// assignmentService handles assignment tracking.
// Deprecated: Assignment tracking is deprecated. Use ExposureService with Exposure tracking instead.
type assignmentService struct {
	amplitude *amplitude.Client
	filter    *assignmentFilter
}

// Track tracks an assignment event.
// Deprecated: Assignment tracking is deprecated. Use ExposureService with Exposure tracking instead.
func (s *assignmentService) Track(assignment *assignment) {
	if s.filter.shouldTrack(assignment) {
		(*s.amplitude).Track(toEvent(assignment))
	}
}

// toEvent converts an assignment to an Amplitude event.
// Deprecated: Assignment tracking is deprecated. Use Exposure tracking instead.
func toEvent(assignment *assignment) amplitude.Event {

	event := amplitude.Event{
		EventType:       "[Experiment] Assignment",
		UserID:          assignment.user.UserId,
		DeviceID:        assignment.user.DeviceId,
		EventProperties: make(map[string]interface{}),
		UserProperties:  make(map[amplitude.IdentityOp]map[string]interface{}),
	}
	if len(assignment.user.Groups) > 0 {
		event.Groups = assignment.user.Groups
	}

	// Loop to set event_properties
	for resultsKey, result := range assignment.results {
		version, _ := result.Metadata["flagVersion"].(float64)
		segmentName, _ := result.Metadata["segmentName"].(string)
		event.EventProperties[fmt.Sprintf("%s.variant", resultsKey)] = result.Key
		if version != 0 && len(segmentName) > 0 {
			details := fmt.Sprintf("v%v rule:%v", version, segmentName)
			event.EventProperties[fmt.Sprintf("%s.details", resultsKey)] = details
		}
	}

	set := make(map[string]interface{})
	unset := make(map[string]interface{})

	// Loop to set user_properties
	for resultsKey, result := range assignment.results {
		flagType, _ := result.Metadata["flagType"].(string)
		isDefault, _ := result.Metadata["default"].(bool)
		if flagType == flagTypeMutualExclusionGroup {
			continue
		} else if isDefault {
			unset[fmt.Sprintf("[Experiment] %s", resultsKey)] = "-"
		} else {
			set[fmt.Sprintf("[Experiment] %s", resultsKey)] = result.Key
		}
	}

	event.UserProperties["$set"] = set
	event.UserProperties["$unset"] = unset

	event.InsertID = fmt.Sprintf("%s %s %d %d", event.UserID, event.DeviceID, hashCode(assignment.Canonicalize()), assignment.timestamp/dayMillis)
	return event
}
