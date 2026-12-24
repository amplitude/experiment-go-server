package experiment_test

import (
	"testing"
	"time"

	"github.com/amplitude/experiment-go-server/pkg/experiment/local"
	"github.com/amplitude/experiment-go-server/pkg/experiment/remote"
	"github.com/stretchr/testify/require"
)

func TestInitializeAfterPanic(t *testing.T) {
	for _, tc := range []struct {
		name       string
		initialize func(string)
	}{
		{"local", func(key string) { local.Initialize(key, nil) }},
		{"remote", func(key string) { remote.Initialize(key, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.PanicsWithValue(t, "api key must be set", func() { tc.initialize("") })

			done := make(chan struct{})
			go func() {
				tc.initialize("valid-key")
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("Initialize blocked after recovering from an empty API key panic")
			}
		})
	}
}
