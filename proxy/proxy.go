package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

func NewHandler(upstream string) (http.HandlerFunc, error) {
	targetURL, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}

	rp := httputil.NewSingleHostReverseProxy(targetURL)
	return func(w http.ResponseWriter, r *http.Request) {
		r.Host = targetURL.Host
		rp.ServeHTTP(w, r)
	}, nil
}
