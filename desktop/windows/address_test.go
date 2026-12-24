package main

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"quantixa.example.com":               "https://quantixa.example.com",
		"  https://QUANTIXA.example.com/a/b": "https://quantixa.example.com",
		"http://192.168.1.20:8787/":          "http://192.168.1.20:8787",
		"192.168.1.20:8787":                  "https://192.168.1.20:8787",
		"https://a.example:443":              "https://a.example",
		"http://a.example:80/x":              "http://a.example",
		"http://[::1]:8787":                  "http://[::1]:8787",
		"":                                   "",
		"not a server":                       "",
		"ftp://a.example":                    "",
		"javascript://a.example":             "",
		"file:///C:/Windows/win.ini":         "",
		"https://user:pass@a.example":        "",
		"http://a.example:99999":             "",
	} {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNeedsWarning(t *testing.T) {
	for in, want := range map[string]bool{
		"http://192.168.1.20:8787": true,
		"http://localhost.example": true,
		"http://localhost:8787":    false,
		"http://127.0.0.1:8787":    false,
		"http://[::1]:8787":        false,
		"https://a.example":        false,
	} {
		if got := needsWarning(in); got != want {
			t.Errorf("needsWarning(%q) = %v", in, got)
		}
	}
}

func TestSiteFile(t *testing.T) {
	for in, want := range map[string]string{
		"https://x.invalid/":                       "index.html",
		"https://x.invalid":                        "index.html",
		"https://x.invalid/function/tasks/?a=b#c":  "function/tasks/index.html",
		"https://x.invalid/function/tasks":         "function/tasks/index.html",
		"https://x.invalid/_next/static/a.js?v=1":  "_next/static/a.js",
		"https://x.invalid/a/%2e%2e/%2e%2e/secret": "",
		"https://x.invalid/a%5Cb.js":               "",
	} {
		if got := siteFile(in); got != want {
			t.Errorf("siteFile(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConnectionProblem(t *testing.T) {
	const http, https = "http://a.example", "https://a.example"
	for _, status := range []int32{9, 14} { // a download, or a page the user left
		if got := connectionProblem(https, status); got != "" {
			t.Errorf("status %d: %q", status, got)
		}
	}
	for status, want := range map[int32]string{5: "certificate", 7: "too long", 13: "no such address", 0: "does not answer", 12: "does not answer"} {
		if got := connectionProblem(http, status); !strings.Contains(got, want) {
			t.Errorf("status %d: %q", status, got)
		}
	}
	if hint := "type http://"; !strings.Contains(connectionProblem(https, 0), hint) || strings.Contains(connectionProblem(http, 0), hint) {
		t.Error("the hint about http is only for https addresses")
	}
}
