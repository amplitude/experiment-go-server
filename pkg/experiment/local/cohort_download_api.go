package local

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/amplitude/experiment-go-server/pkg/experiment"
	"github.com/amplitude/experiment-go-server/pkg/logger"
)

const cohortRequestDelay = 100 * time.Millisecond

type cohortDownloadApi interface {
	getCohort(cohortID string, cohort *Cohort) (*Cohort, error)
}

type directCohortDownloadApi struct {
	ApiKey        string
	SecretKey     string
	MaxCohortSize int
	ServerUrl     string
	log           *logger.Logger
}

func newDirectCohortDownloadApi(apiKey, secretKey string,
	maxCohortSize int,
	serverUrl string,
	logLevel logger.LogLevel,
	loggerProvider logger.LoggerProvider) *directCohortDownloadApi {
	api := &directCohortDownloadApi{
		ApiKey:        apiKey,
		SecretKey:     secretKey,
		MaxCohortSize: maxCohortSize,
		ServerUrl:     serverUrl,
		log:           logger.New(logLevel, loggerProvider),
	}
	return api
}

func (api *directCohortDownloadApi) getCohort(cohortID string, cohort *Cohort) (*Cohort, error) {
	api.log.Debug("getCohortMembers(%s): start", cohortID)
	errors := 0
	client := &http.Client{}

	for {
		response, err := api.getCohortMembersRequest(client, cohortID, cohort)
		if err != nil {
			api.log.Error("getCohortMembers(%s): request-status error %d - %v", cohortID, errors, err)
			errors++
			if errors >= 3 || func(err error) bool {
				switch err.(type) {
				case *cohortTooLargeException:
					return true
				default:
					return false
				}
			}(err) {
				return nil, err
			}
			time.Sleep(cohortRequestDelay)
			continue
		}

		if response.StatusCode == http.StatusOK {
			var cohortInfo struct {
				Id           string   `json:"cohortId"`
				LastModified int64    `json:"lastModified"`
				Size         int      `json:"size"`
				MemberIds    []string `json:"memberIds"`
				GroupType    string   `json:"groupType"`
			}
			decodeErr := json.NewDecoder(response.Body).Decode(&cohortInfo)
			_ = response.Body.Close()
			if decodeErr != nil {
				return nil, decodeErr
			}
			api.log.Debug("getCohortMembers(%s): end - resultSize=%d", cohortID, cohortInfo.Size)
			return &Cohort{
				Id:           cohortInfo.Id,
				LastModified: cohortInfo.LastModified,
				Size:         cohortInfo.Size,
				MemberIds:    cohortInfo.MemberIds,
				GroupType: func() string {
					if cohortInfo.GroupType == "" {
						return userGroupType
					}
					return cohortInfo.GroupType
				}(),
			}, nil
		} else if response.StatusCode == http.StatusNoContent {
			_ = response.Body.Close()
			api.log.Debug("getCohortMembers(%s): Cohort not modified", cohortID)
			return nil, nil
		} else if response.StatusCode == http.StatusRequestEntityTooLarge {
			_ = response.Body.Close()
			return nil, &cohortTooLargeException{Message: "Cohort exceeds max cohort size of " + strconv.Itoa(api.MaxCohortSize)}
		} else {
			_ = response.Body.Close()
			err := &httpErrorResponseException{StatusCode: response.StatusCode, Message: "Unexpected response code"}
			if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
				return nil, err
			}
			errors++
			if errors >= 3 {
				return nil, err
			}
			time.Sleep(cohortRequestDelay)
		}
	}
}

func (api *directCohortDownloadApi) getCohortMembersRequest(client *http.Client, cohortID string, cohort *Cohort) (*http.Response, error) {
	req, err := http.NewRequest("GET", api.buildCohortURL(cohortID, cohort), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Basic "+api.getBasicAuth())
	req.Header.Set("X-Amp-Exp-Library", fmt.Sprintf("experiment-go-server/%v", experiment.VERSION))
	return client.Do(req)
}

func (api *directCohortDownloadApi) getBasicAuth() string {
	auth := api.ApiKey + ":" + api.SecretKey
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

func (api *directCohortDownloadApi) buildCohortURL(cohortID string, cohort *Cohort) string {
	url := api.ServerUrl + "/sdk/v1/cohort/" + cohortID + "?maxCohortSize=" + strconv.Itoa(api.MaxCohortSize)
	if cohort != nil {
		url += "&lastModified=" + strconv.FormatInt(cohort.LastModified, 10)
	}
	return url
}
