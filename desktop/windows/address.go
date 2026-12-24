package main

import (
	"net/url"
	"path"
	"strconv"
	"strings"
)

// normalize returns the server's scheme://host[:port] for what the user typed,
// or "" when it is not an http or https address.
func normalize(input string) string {
	s := strings.TrimSpace(input)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	return origin(s)
}

// origin returns scheme://host[:port] of an http or https address, or "".
func origin(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.User != nil || u.Hostname() == "" {
		return ""
	}
	scheme, host, port := strings.ToLower(u.Scheme), strings.ToLower(u.Hostname()), u.Port()
	if scheme != "http" && scheme != "https" {
		return ""
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port == "" || scheme == "http" && port == "80" || scheme == "https" && port == "443" {
		return scheme + "://" + host
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return ""
	}
	return scheme + "://" + host + ":" + port
}

// needsWarning reports whether passwords would cross a network unencrypted.
func needsWarning(server string) bool {
	u, err := url.Parse(server)
	if err != nil || u.Scheme != "http" {
		return false
	}
	h := u.Hostname()
	return h != "localhost" && h != "127.0.0.1" && h != "::1"
}

// siteFile maps the path of an address to a file of a static site, or "" if it
// leaves the site.
func siteFile(address string) string {
	u, err := url.Parse(address)
	if err != nil || strings.Contains(u.Path, "..") || strings.ContainsAny(u.Path, "\\\x00") {
		return ""
	}
	p := strings.TrimPrefix(u.Path, "/")
	switch {
	case p == "" || strings.HasSuffix(p, "/"):
		return p + "index.html"
	case path.Ext(p) == "":
		return p + "/index.html"
	}
	return p
}

func hostname(server string) string {
	u, err := url.Parse(server)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// connectionProblem explains WebView2's reason for not showing a page of the
// server. It returns "" when the window still shows the page before it: a
// download started, the user went elsewhere, or the app refused the address.
func connectionProblem(server string, webErrorStatus int32) string {
	switch webErrorStatus {
	case 9, 14:
		return ""
	case 1, 2, 3, 4, 5:
		return "Its certificate is not valid, so the connection was stopped."
	case 7:
		return "It took too long to answer."
	case 13:
		return "There is no such address. Check it for typing mistakes and check your internet connection."
	case 17, 18:
		return "It needs a user name and password."
	}
	reason := "It does not answer. Check the address, and that the server is running."
	if strings.HasPrefix(server, "https://") { // also reported when the server only knows http
		reason += " If it has no certificate, type http:// in front of the address."
	}
	return reason
}
