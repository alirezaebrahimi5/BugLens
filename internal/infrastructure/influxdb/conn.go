package influxdb

import (
	"BugLens/internal/pkg/config"
	"github.com/InfluxCommunity/influxdb3-go/v2/influxdb3"
	"net/http"
	"time"
)

// NewClient returns a new *influxdb3.Client based on the given config
func NewClient(influxConfig config.InfluxDBConfig) (*influxdb3.Client, error) {
	transport := &http.Transport{
		MaxIdleConns:        100,              // TODO: add to config
		MaxIdleConnsPerHost: 100,              // TODO: add to config
		IdleConnTimeout:     90 * time.Second, // TODO: add to config
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second, // TODO: add to config
	}

	client, err := influxdb3.New(influxdb3.ClientConfig{
		Host:       influxConfig.URL,
		Token:      influxConfig.Token,
		HTTPClient: httpClient,
	})
	if err != nil {
		return nil, err
	}

	return client, nil
}
