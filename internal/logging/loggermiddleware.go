package logging

import (
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/hlog"
	"github.com/softwaresale/money-tracker-api/api"
)

type loggerMiddleware struct {
	next http.Handler
}

func HttpLoggingMiddleware(logger zerolog.Logger) api.MiddlewareFunc {

	var hlogConfigs = []api.MiddlewareFunc{
		hlog.NewHandler(logger),
		hlog.UserAgentHandler("userAgent"),
		hlog.MethodHandler("method"),
		hlog.URLHandler("url"),
		hlog.AccessHandler(func(r *http.Request, status, size int, duration time.Duration) {
			hlog.FromRequest(r).Info().Dur("duration", duration).Int("status", status).Msg("handled HTTP request")
		}),
	}

	return func(next http.Handler) http.Handler {
		for i := range hlogConfigs {
			next = hlogConfigs[len(hlogConfigs)-1-i](next)
		}

		return &loggerMiddleware{
			next: next,
		}
	}
}

func (l *loggerMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	l.next.ServeHTTP(w, r)
	dur := time.Since(start)

	hlog.FromRequest(r).Info().Dur("duration", dur).Msg("handled request")
}
