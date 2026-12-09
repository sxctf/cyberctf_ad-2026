package authz

import "strings"

func newPathMatcher() PathMatcher { return CanonicalMatcher{} }

func resolveMethod(raw string) Resolution {
	if m, ok := Canonicalize(raw); ok {
		return Resolution{AuthzMethod: m, RouteMethod: m, Fallback: Deny, OK: true}
	}
	if r, ok := recoverRoute(raw); ok {
		return Resolution{AuthzMethod: "", RouteMethod: r, Fallback: Authenticated, OK: true}
	}
	return Resolution{Fallback: Deny}
}

func recoverRoute(raw string) (string, bool) {
	parts := make([]string, 0, 2)
	for _, p := range strings.Split(raw, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) != 2 {
		return "", false
	}
	svc, ok := canonicalService(parts[0])
	if !ok || !methodRe.MatchString(parts[1]) {
		return "", false
	}
	return "/" + svc + "/" + parts[1], true
}
