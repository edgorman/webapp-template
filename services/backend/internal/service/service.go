package service

import (
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/repository"
)

type Config struct {
	Environment   string
	Commit        string
	AllowedOrigin string
	Logger        *slog.Logger
}

type Service struct {
	cfg           Config
	notes         repository.NoteRepository
	users         repository.UserRepository
	verifier      repository.TokenVerifier
	ipLimiter     *rateLimiter
	callerLimiter *rateLimiter
	authModes     map[string]authMode
}

type authMode int

const (
	authNone authMode = iota
	authOptional
	authRequired
)

func routeAuthModes() (map[string]authMode, error) {
	spec, err := api.GetSwagger()
	if err != nil {
		return nil, err
	}

	modes := make(map[string]authMode)
	for path, item := range spec.Paths.Map() {
		for method, operation := range item.Operations() {
			modes[method+" "+path] = authModeOf(operation.Security)
		}
	}
	return modes, nil
}

func authModeOf(security *openapi3.SecurityRequirements) authMode {
	if security == nil || len(*security) == 0 {
		return authNone
	}
	for _, requirement := range *security {
		if len(requirement) == 0 {
			return authOptional
		}
	}
	return authRequired
}

func New(
	cfg Config,
	notes repository.NoteRepository,
	users repository.UserRepository,
	verifier repository.TokenVerifier,
) *Service {
	modes, err := routeAuthModes()
	if err != nil {
		panic("service: reading the embedded OpenAPI spec: " + err.Error())
	}

	return &Service{
		authModes:     modes,
		cfg:           cfg,
		notes:         notes,
		users:         users,
		verifier:      verifier,
		ipLimiter:     newRateLimiter(requestsPerIP),
		callerLimiter: newRateLimiter(requestsPerCaller),
	}
}

func (s *Service) logger() *slog.Logger {
	if s.cfg.Logger != nil {
		return s.cfg.Logger
	}
	return slog.Default()
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	api.HandlerWithOptions(s, api.StdHTTPServerOptions{BaseRouter: mux, ErrorHandlerFunc: badRequest})

	// CORS is outermost because ServeMux answers an OPTIONS preflight with 405.
	return withCORS(s.cfg.AllowedOrigin, rateLimited(s.ipLimiter, clientIP, s.authenticate(mux)))
}

func (s *Service) authenticate(mux *http.ServeMux) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		switch s.authModes[pattern] {
		case authRequired:
			requireAuth(s.verifier, rateLimited(s.callerLimiter, callerKey, mux.ServeHTTP))(w, r)
		case authOptional:
			optionalAuth(s.verifier, mux.ServeHTTP)(w, r)
		default:
			mux.ServeHTTP(w, r)
		}
	}
}
