package logs

import (
	"os"
	"time"

	"github.com/colintran2205/go-boilerplates/internal/config"
	"github.com/newrelic/go-agent/v3/newrelic"
)

type LoggerService struct {
	nr *newrelic.Application
}

func NewLoggerService(cfg *config.ObservabilityConfig) *LoggerService {
	service := &LoggerService{}

	if cfg.NewRelic.LicenseKey == "" {
		return service
	}

	var opts []newrelic.ConfigOption
	opts = append(opts,
		newrelic.ConfigAppName(cfg.ServiceName),
		newrelic.ConfigLicense(cfg.NewRelic.LicenseKey),
		newrelic.ConfigAppLogForwardingEnabled(cfg.NewRelic.AppLogForwardingEnabled),
		newrelic.ConfigDistributedTracerEnabled(cfg.NewRelic.DistributedTracingEnabled),
	)

	if cfg.NewRelic.DebugLogging {
		opts = append(opts, newrelic.ConfigDebugLogger(os.Stdout))
	}

	app, err := newrelic.NewApplication(opts...)
	if err != nil {
		return service
	}

	service.nr = app
	return service
}

func (ls *LoggerService) Shutdown() {
	if ls.nr != nil {
		ls.nr.Shutdown(10 * time.Second)
	}
}

func (ls *LoggerService) GetApplication() *newrelic.Application {
	return ls.nr
}
