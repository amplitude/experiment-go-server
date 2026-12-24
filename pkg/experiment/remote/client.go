package remote

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amplitude/experiment-go-server/pkg/experiment"

	"github.com/amplitude/experiment-go-server/pkg/logger"
)

var clients = map[string]*Client{}
var initMutex = sync.Mutex{}

type Client struct {
	log    *logger.Logger
	apiKey string
	config *Config
	client *http.Client
}

func Initialize(apiKey string, config *Config) *Client {
	initMutex.Lock()
	defer initMutex.Unlock()
	client := clients[apiKey]
	if client == nil {
		if apiKey == "" {
			panic("api key must be set")
		}
		config = fillConfigDefaults(config)
		client = &Client{
			log:    logger.New(config.LogLevel, config.LoggerProvider),
			apiKey: apiKey,
			config: config,
			client: &http.Client{},
		}
		client.log.Debug("config: %v", *config)
		clients[apiKey] = client
	}
	return client
}

// Deprecated: Use FetchV2
func (c *Client) Fetch(user *experiment.User) (map[string]experiment.Variant, error) {
	variants, err := c.FetchV2(user)
	if err != nil {
		return nil, err
	}
	results := filterDefaultVariants(variants)
	return results, nil
}

// FetchV2 fetches variants for a user from the remote evaluation service.
// Unlike Fetch, this method returns all variants, including default variants.
func (c *Client) FetchV2(user *experiment.User) (map[string]experiment.Variant, error) {
	ctx := context.Background()
	return c.FetchV2WithContext(user, ctx)
}

// FetchV2WithContext fetches variants for a user from the remote evaluation service with a context.
func (c *Client) FetchV2WithContext(user *experiment.User, ctx context.Context) (map[string]experiment.Variant, error) {
	return c.FetchV2WithContextAndOptions(user, ctx, nil)
}

// FetchV2WithOptions fetches variants for a user from the remote evaluation service with options.
func (c *Client) FetchV2WithOptions(user *experiment.User, fetchOptions *FetchOptions) (map[string]experiment.Variant, error) {
	ctx := context.Background()
	return c.FetchV2WithContextAndOptions(user, ctx, fetchOptions)
}

// FetchV2WithContextAndOptions fetches variants for a user from the remote evaluation service with a context and options.
func (c *Client) FetchV2WithContextAndOptions(user *experiment.User, ctx context.Context, fetchOptions *FetchOptions) (map[string]experiment.Variant, error) {
	variants, err := c.doFetch(ctx, user, c.config.FetchTimeout, fetchOptions)
	if err != nil {
		c.log.Error("fetch error: %v", err)
		if c.config.RetryBackoff.FetchRetries > 0 && shouldRetryFetch(err) {
			return c.retryFetch(ctx, user, fetchOptions, err)
		} else {
			return nil, err
		}
	}
	return variants, err
}

func (c *Client) doFetch(ctx context.Context, user *experiment.User, timeout time.Duration, fetchOptions *FetchOptions) (map[string]experiment.Variant, error) {
	requestUser := *user
	addLibraryContext(&requestUser)
	endpoint, err := url.Parse(c.config.ServerUrl)
	if err != nil {
		return nil, err
	}
	endpoint.Path = path.Join(endpoint.Path, "sdk/v2/vardata")
	if c.config.Debug {
		endpoint.RawQuery = fmt.Sprintf("d=%s", randStringRunes(5))
	}
	jsonBytes, err := json.Marshal(&requestUser)
	if err != nil {
		return nil, err
	}
	c.log.Debug("fetch variants for user %s", string(jsonBytes))
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Api-Key %s", c.apiKey))
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("X-Amp-Exp-User", base64.StdEncoding.EncodeToString(jsonBytes))
	if fetchOptions != nil {
		if fetchOptions.FlagKeys != nil {
			flagKeysJSON, err := json.Marshal(fetchOptions.FlagKeys)
			if err != nil {
				return nil, err
			}
			req.Header.Set("X-Amp-Exp-Flag-Keys", base64.RawURLEncoding.EncodeToString(flagKeysJSON))
		}
		if fetchOptions.TracksAssignment {
			req.Header.Set("X-Amp-Exp-Track", "track")
		} else {
			req.Header.Set("X-Amp-Exp-Track", "no-track")
		}
		if fetchOptions.TracksExposure {
			req.Header.Set("X-Amp-Exp-Exposure-Track", "track")
		} else {
			req.Header.Set("X-Amp-Exp-Exposure-Track", "no-track")
		}
	}
	c.log.Debug("fetch request: %v", req)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	c.log.Debug("fetch response: %v", *resp)
	if resp.StatusCode != http.StatusOK {
		return nil, &fetchError{StatusCode: resp.StatusCode, Message: resp.Status, RetryAfter: resp.Header.Get("Retry-After")}
	}
	return c.parseResponse(resp)
}

func (c *Client) retryFetch(ctx context.Context, user *experiment.User, fetchOptions *FetchOptions, err error) (map[string]experiment.Variant, error) {
	var variants map[string]experiment.Variant
	delay := c.config.RetryBackoff.FetchRetryBackoffMin
	for i := 0; i < c.config.RetryBackoff.FetchRetries; i++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		c.log.Debug("retry attempt %v", i)
		waitDelay := delay
		if retryAfter, ok := retryAfterDelay(err, c.config.RetryBackoff.FetchRetryBackoffMax); !ok {
			return nil, err
		} else if retryAfter > waitDelay {
			waitDelay = retryAfter
		}
		timer := time.NewTimer(waitDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
		variants, err = c.doFetch(ctx, user, c.config.RetryBackoff.FetchRetryTimeout, fetchOptions)
		if err == nil && variants != nil {
			c.log.Debug("retry attempt %v success", i)
			return variants, nil
		}
		c.log.Debug("retry attempt %v error: %v", i, err)
		if err != nil && !shouldRetryFetch(err) {
			return nil, err
		}
		delay = time.Duration(math.Min(
			float64(delay)*c.config.RetryBackoff.FetchRetryBackoffScalar,
			float64(c.config.RetryBackoff.FetchRetryBackoffMax)),
		)
	}
	c.log.Error("fetch retries failed after %v attempts: %v", c.config.RetryBackoff.FetchRetries, err)
	return nil, err
}

func retryAfterDelay(err error, max time.Duration) (time.Duration, bool) {
	fetchErr, ok := err.(*fetchError)
	if !ok || (fetchErr.StatusCode != http.StatusTooManyRequests && fetchErr.StatusCode != http.StatusServiceUnavailable) {
		return 0, true
	}
	value := strings.TrimSpace(fetchErr.RetryAfter)
	seconds, parseErr := strconv.ParseInt(value, 10, 64)
	if errors.Is(parseErr, strconv.ErrRange) {
		return 0, false
	}
	if parseErr == nil {
		if seconds < 0 {
			return 0, true
		}
		if seconds > int64(max/time.Second) {
			return 0, false
		}
		return time.Duration(seconds) * time.Second, true
	}
	retryAt, timeErr := http.ParseTime(value)
	if timeErr != nil {
		return 0, true
	}
	wait := time.Until(retryAt)
	if wait > max {
		return 0, false
	}
	if wait < 0 {
		return 0, true
	}
	return wait, true
}

func (c *Client) parseResponse(resp *http.Response) (map[string]experiment.Variant, error) {
	variants := make(map[string]experiment.Variant)
	err := json.NewDecoder(resp.Body).Decode(&variants)
	if err != nil {
		return nil, err
	}
	c.log.Debug("parsed variants from response: %v", variants)
	return variants, nil
}

func addLibraryContext(user *experiment.User) {
	if user.Library == "" {
		user.Library = fmt.Sprintf("experiment-go-server/%v", experiment.VERSION)
	}
}

// Helper

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func randStringRunes(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func shouldRetryFetch(err error) bool {
	if err, ok := err.(*fetchError); ok {
		return err.StatusCode < 400 || err.StatusCode >= 500 || err.StatusCode == 429
	}
	return true
}

func filterDefaultVariants(variants map[string]experiment.Variant) map[string]experiment.Variant {
	results := make(map[string]experiment.Variant)
	for key, variant := range variants {
		isDefault, ok := variant.Metadata["default"].(bool)
		if !ok {
			isDefault = false
		}
		isDeployed, ok := variant.Metadata["deployed"].(bool)
		if !ok {
			isDeployed = true
		}
		if !isDefault && isDeployed {
			results[key] = variant
		}
	}
	return results
}
