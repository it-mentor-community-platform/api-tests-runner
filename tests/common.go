// Package tests provides common test attributes and constants
package tests

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
	"time"
)

const TestDescriptionAttr = "description"
const TestRequestStartMarker = "REQUEST_START"
const TestRequestEndMarker = "REQUEST_END"
const TestResponseStartMarker = "RESPONSE_START"
const TestResponseEndMarker = "RESPONSE_END"

var baseURL = flag.String("base-url", "http://to_be_provided:8080", "API base URL to test")
var dryRun = flag.Bool("dry-run", false, "Dry run mode, do not actually run tests")
var deployAvailable = true

type dumps struct {
	req  []byte
	resp []byte
}

type checker struct {
	t     *testing.T
	dumps *dumps
	err   error
}

var client = &http.Client{
	Timeout: 30 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func DoRequest(t *testing.T, method, path string, form *url.Values) (*http.Response, *checker) {
	t.Helper()
	c := NewChecker(t)
	if IsDryRun() {
		return &http.Response{StatusCode: http.StatusTeapot, Header: http.Header{}, Body: http.NoBody}, c
	}
	if !deployAvailable {
		c.err = fmt.Errorf("деплой недоступен: %s", *baseURL)
		return nil, c
	}
	var body io.Reader = nil
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(t.Context(), method, *baseURL+path, body)
	if err != nil {
		c.err = fmt.Errorf("ошибка при создании запроса: %s", err)
		return nil, c
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	reqDump, _ := httputil.DumpRequestOut(req, true)

	resp, err := client.Do(req)
	if err != nil {
		c.dumps.req = reqDump
		c.err = fmt.Errorf("ошибка при отправке запроса: %s", err)
		return nil, c
	}

	respDump, _ := httputil.DumpResponse(resp, true)

	c.dumps.req = reqDump
	c.dumps.resp = respDump
	return resp, c
}

func NewChecker(t *testing.T) *checker {
	return &checker{t: t, dumps: &dumps{}}
}

func (c *checker) Assert(name string, desc string, fn func(t *testing.T)) {
	c.t.Helper()

	c.t.Run(name, func(t *testing.T) {
		t.Attr(TestDescriptionAttr, desc)

		if c.dumps != nil {
			t.Log(TestRequestStartMarker)
			t.Log(string(c.dumps.req))
			t.Log(TestRequestEndMarker)

			t.Log(TestResponseStartMarker)
			t.Log(string(c.dumps.resp))
			t.Log(TestResponseEndMarker)
		}
		if c.HasErr() {
			t.Skip(c.err)
		}
		if IsDryRun() || !deployAvailable {
			t.SkipNow()
		}
		fn(t)
	})
}

func (c *checker) HasErr() bool {
	return c.err != nil
}
func (c *checker) SetErr(e error) {
	c.err = e
}

func DeployIsReachable(t *testing.T) {
	c := NewChecker(t)
	c.Assert("deploy is reachable", "Деплой доступен для проверки т.е. имеет публичный IP адрес", func(t *testing.T) {
		setDeployUnavailable := func(format string, args ...any) {
			deployAvailable = false
			t.Fatalf(format, args...)
		}

		u, err := url.Parse(*baseURL)
		if err != nil {
			setDeployUnavailable("Не удалось разобрать URL: %v", err)
		}

		addrs, err := net.LookupHost(u.Hostname())
		if err != nil {
			setDeployUnavailable("Не найдено адресов для хоста %q: %v", u.Hostname(), err)
		}
		for _, a := range addrs {
			ip := net.ParseIP(a)
			if ip == nil {
				setDeployUnavailable("Недопустимый адрес %q для хоста %q", a, u.Hostname())
			}
			if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsPrivate() || ip.IsUnspecified() {
				setDeployUnavailable("Адрес %q недоступен из публичного интернета", a)
			}
		}

		if _, c = DoRequest(t, http.MethodGet, "", nil); c.err != nil {
			setDeployUnavailable("%v", c.err)
		}
	})
}

func IsDryRun() bool {
	return *dryRun
}
