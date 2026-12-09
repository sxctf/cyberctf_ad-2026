package authz

import (
	"regexp"
	"strings"
)

type Resolution struct {
	AuthzMethod string
	RouteMethod string
	Fallback    Access
	OK          bool
}

type PathMatcher interface {
	Match(policyPath, requestPath string) bool
}

var matcher = newPathMatcher()

func pathMatches(policyPath, requestPath string) bool {
	return matcher.Match(policyPath, requestPath)
}

type CanonicalMatcher struct{}

func (CanonicalMatcher) Match(policyPath, requestPath string) bool {
	req, ok := Canonicalize(requestPath)
	if !ok {
		return false
	}
	if svc, found := strings.CutSuffix(policyPath, "/*"); found {
		svcCanon, ok := canonicalService(strings.TrimPrefix(svc, "/"))
		if !ok {
			return false
		}
		reqSvc, _ := splitCanonical(req)
		return reqSvc == svcCanon
	}
	pol, ok := Canonicalize(policyPath)
	return ok && pol == req
}

var (
	serviceRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)
	methodRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func Canonicalize(p string) (string, bool) {
	if p == "" || len(p) > 256 {
		return "", false
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	parts := strings.Split(p[1:], "/")
	if len(parts) != 2 {
		return "", false
	}
	svc, ok := canonicalService(parts[0])
	if !ok || !methodRe.MatchString(parts[1]) {
		return "", false
	}
	return "/" + svc + "/" + parts[1], true
}

func canonicalService(s string) (string, bool) {
	if !serviceRe.MatchString(s) {
		return "", false
	}
	return s, true
}

func splitCanonical(p string) (service, method string) {
	s, m, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
	return s, m
}

func ServiceOf(canonical string) string {
	s, _ := splitCanonical(canonical)
	return s
}
