package local

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amplitude/experiment-go-server/internal/evaluation"
	"github.com/amplitude/experiment-go-server/pkg/experiment"
	"github.com/amplitude/experiment-go-server/pkg/logger"
)

func TestFlagConfigHTTPErrorKeepsCachedFlags(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	storage := newInMemoryFlagConfigStorage()
	storage.putFlagConfig(&evaluation.Flag{Key: "cached"})
	config := &Config{LogLevel: logger.Error, LoggerProvider: logger.NewDefault()}
	poller := newFlagConfigPoller(newFlagConfigApiV2("key", server.URL, time.Second), config, storage, nil, nil).(*flagConfigPoller)

	if err := poller.updateFlagConfigs(); err == nil {
		t.Fatal("expected HTTP 500 to fail the refresh")
	}
	if storage.getFlagConfig("cached") == nil {
		t.Fatal("HTTP error removed the cached flag")
	}
}

func TestCohortDownloadRetriesHTTP500(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cohortId":"cohort","lastModified":1,"size":1,"memberIds":["user"]}`))
	}))
	defer server.Close()

	storage := newInMemoryCohortStorage()
	api := newDirectCohortDownloadApi("key", "secret", 100, server.URL, logger.Error, logger.NewDefault())
	loader := newCohortLoader(api, storage, logger.Error, logger.NewDefault())
	loader.downloadCohorts(map[string]struct{}{"cohort": {}})

	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("expected two requests, got %d", got)
	}
	if cohort := storage.getCohort("cohort"); cohort == nil || len(cohort.MemberIds) != 1 || cohort.MemberIds[0] != "user" {
		t.Fatalf("cohort was not loaded after retry: %#v", cohort)
	}
}

func TestCohortDownloadDoesNotRetryAuthErrors(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var requests int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&requests, 1)
				w.WriteHeader(status)
			}))
			defer server.Close()

			api := newDirectCohortDownloadApi("key", "secret", 100, server.URL, logger.Error, logger.NewDefault())
			_, err := api.getCohort("cohort", nil)
			if responseErr, ok := err.(*httpErrorResponseException); !ok || responseErr.StatusCode != status {
				t.Fatalf("expected HTTP %d error, got %v", status, err)
			}
			if got := atomic.LoadInt32(&requests); got != 1 {
				t.Fatalf("expected one request, got %d", got)
			}
		})
	}
}

func TestEvaluateV2TracksExposureWithoutService(t *testing.T) {
	log := logger.New(logger.Error, logger.NewDefault())
	storage := newInMemoryFlagConfigStorage()
	storage.putFlagConfig(&evaluation.Flag{
		Key:      "flag",
		Variants: map[string]*evaluation.Variant{"on": {Key: "on", Value: "on"}},
		Segments: []*evaluation.Segment{{Variant: "on"}},
	})
	client := &Client{
		log:               log,
		config:            &Config{},
		engine:            evaluation.NewEngine(log),
		cohortStorage:     newInMemoryCohortStorage(),
		flagConfigStorage: storage,
	}

	variants, err := client.EvaluateV2WithOptions(&experiment.User{UserId: "user"}, &EvaluateOptions{TracksExposure: true})
	if err != nil {
		t.Fatalf("evaluation failed: %v", err)
	}
	if variant, ok := variants["flag"]; !ok || variant.Key != "on" || variant.Value != "on" {
		t.Fatalf("expected evaluated variant, got %#v", variants)
	}
}
