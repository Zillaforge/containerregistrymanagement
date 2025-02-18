package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

var _url *url.URL

func ProxyHandler(c *gin.Context) {
	director := func(req *http.Request) {
		req.Header.Add("X-Forwarded-Host", req.Host)
		req.Header.Add("X-Origin-Host", _url.Host)
		req.URL.Scheme = _url.Scheme
		req.URL.Host = _url.Host
	}
	proxy := &httputil.ReverseProxy{Director: director}
	proxy.ModifyResponse = func(r *http.Response) error {
		if mviper.GetString("image_registry.provider") == "harbor" {
			if r.Header.Get("Www-Authenticate") != "" {
				r.Header.Set(
					"Www-Authenticate",
					fmt.Sprintf(`Bearer realm="%s/service/token",service="harbor-registry"`, mviper.GetString("proxy.scopes.external_domain")),
				)
			}
		}
		return nil
	}
	proxy.ServeHTTP(c.Writer, c.Request)
}

func SetURL(u *url.URL) {
	_url = u
}
