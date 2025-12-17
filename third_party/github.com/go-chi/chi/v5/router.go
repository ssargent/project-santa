package chi

import (
	"context"
	"net/http"
	"strings"
)

type Router struct {
	routes []route
}

type route struct {
	method   string
	segments []string
	handler  http.Handler
}

func NewRouter() *Router {
	return &Router{routes: []route{}}
}

func (r *Router) Get(pattern string, handler http.HandlerFunc) {
	r.routes = append(r.routes, route{method: http.MethodGet, segments: split(pattern), handler: handler})
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	for _, rt := range r.routes {
		if req.Method != rt.method {
			continue
		}

		params, ok := match(rt.segments, split(req.URL.Path))
		if !ok {
			continue
		}

		ctx := context.WithValue(req.Context(), paramsKey, params)
		rt.handler.ServeHTTP(w, req.WithContext(ctx))
		return
	}

	http.NotFound(w, req)
}

func URLParam(r *http.Request, key string) string {
	params, _ := r.Context().Value(paramsKey).(map[string]string)
	return params[key]
}

type contextKey string

const paramsKey contextKey = "chi_route_params"

func split(path string) []string {
	parts := strings.Split(path, "/")
	var segments []string
	for _, p := range parts {
		if p == "" {
			continue
		}
		segments = append(segments, p)
	}
	return segments
}

func match(patternSegments, pathSegments []string) (map[string]string, bool) {
	if len(patternSegments) != len(pathSegments) {
		return nil, false
	}

	params := make(map[string]string)
	for i, pat := range patternSegments {
		if strings.HasPrefix(pat, "{") && strings.HasSuffix(pat, "}") {
			key := strings.TrimSuffix(strings.TrimPrefix(pat, "{"), "}")
			params[key] = pathSegments[i]
			continue
		}

		if pat != pathSegments[i] {
			return nil, false
		}
	}

	return params, true
}
