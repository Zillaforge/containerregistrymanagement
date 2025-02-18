package metrics

import (
	EB "github.com/asaskevich/EventBus"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	metricEP = EB.New()
	hdr      = promhttp.Handler()
)

const (
	namespace                 = "iam"
	overAllScrapeMetricsTopic = "overall_scrape_metrics"
)

func init() {
	// metricEP.Subscribe(overAllScrapeMetricsTopic, doProjectFrozen)
	// metricEP.Subscribe(overAllScrapeMetricsTopic, doMemberFrozen)
	// metricEP.Subscribe(overAllScrapeMetricsTopic, doUserFrozen)
}

func Metrics(c *gin.Context) {

	Publish(overAllScrapeMetricsTopic)
	hdr.ServeHTTP(c.Writer, c.Request)
}

func Publish(topic string, args ...interface{}) {
	metricEP.Publish(topic, args...)
}
