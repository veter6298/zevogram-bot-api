package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

const maxRequestBody = 26 << 20 // 25 MiB upload + 1 MiB overhead

// NewProxy forwards Bot API requests to the canonical ZevoGram gateway.
// The token stays in the URL and is never logged by this service.
func NewProxy(upstream string) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(strings.TrimRight(upstream, "/"))
	if err != nil {
		return nil, err
	}
	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = strings.TrimSuffix(target.Path, "/") + req.URL.Path
			req.Host = target.Host
			req.Header.Set("X-ZevoGram-Bot-API-Proxy", "zevogram-bot-api")
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeAPIError(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", err.Error())
		},
	}
	return proxy, nil
}

func writeAPIError(w http.ResponseWriter, status int, description, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	body := map[string]any{"ok": false, "error_code": status, "description": description}
	if detail != "" {
		body["detail"] = detail
	}
	_ = json.NewEncoder(w).Encode(body)
}

// Handler exposes the standalone Bot API service.
func Handler(upstream string) (http.Handler, error) {
	proxy, err := NewProxy(upstream)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"service":"zevogram-bot-api"}`+"\n")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, "/file/bot") {
			proxy.ServeHTTP(w, r)
			return
		}
		if !strings.HasPrefix(path, "/bot") {
			writeAPIError(w, http.StatusNotFound, "METHOD_NOT_FOUND", "")
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		}
		rest := strings.TrimPrefix(path, "/bot")
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			writeAPIError(w, http.StatusNotFound, "METHOD_NOT_FOUND", "")
			return
		}
		method, ok := Lookup(rest[slash+1:])
		if !ok || method.Disabled {
			writeAPIError(w, http.StatusNotImplemented, "METHOD_NOT_FOUND", "")
			return
		}
		proxy.ServeHTTP(w, r)
	})
	return mux, nil
}
