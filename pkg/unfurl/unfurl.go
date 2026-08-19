package unfurl

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/html"
)

const (
	requestTimeout = 8 * time.Second
	dialTimeout    = 4 * time.Second
	maxRedirects   = 3
	maxBodyBytes = 2 * 1024 * 1024
	userAgent = "KaifinnBot/1.0 (+link preview)"
)

type Preview struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	SiteName    string `json:"site_name"`
}

var ErrNotAllowed = errors.New("url is not allowed")

func blocked(ip net.IP) bool {
	return ip == nil ||
		ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast()
}

// SSRF check
func guardDial(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return ErrNotAllowed
	}
	if blocked(net.ParseIP(host)) {
		return fmt.Errorf("%w: %s", ErrNotAllowed, host)
	}
	return nil
}

var client = &http.Client{
	Timeout: requestTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return ErrNotAllowed
		}
		return nil
	},
	Transport: &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: dialTimeout,
			Control: guardDial,
		}).DialContext,
		TLSHandshakeTimeout: dialTimeout,
	},
}



func Fetch(raw string) (*Preview, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, ErrNotAllowed
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Host == "" {
		return nil, ErrNotAllowed
	}

	if preview, ok := youtubePreview(parsed); ok {
		return preview, nil
	}

	req, err := http.NewRequest(http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, ErrNotAllowed
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	final := res.Request.URL
	preview := &Preview{URL: final.String()}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream returned %d", res.StatusCode)
	}
	// an image or a PDF has no metadata to read, and no reason to be downloaded
	if !strings.Contains(strings.ToLower(res.Header.Get("Content-Type")), "text/html") {
		return preview, nil
	}

	parse(io.LimitReader(res.Body, maxBodyBytes), final, preview)
	return preview, nil
}

func parse(body io.Reader, base *url.URL, out *Preview) {
	z := html.NewTokenizer(body)

	for {
		switch z.Next() {
		case html.ErrorToken:
			return

		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			switch string(name) {
			case "meta":
				readMeta(attrs(z, hasAttr), out)
			case "title":
				if out.Title == "" && z.Next() == html.TextToken {
					out.Title = strings.TrimSpace(string(z.Text()))
				}
			case "body":
				goto done
			}

		case html.EndTagToken:
			if name, _ := z.TagName(); string(name) == "head" {
				goto done
			}
		}
	}

done:

	if out.ImageURL != "" {
		if ref, err := url.Parse(out.ImageURL); err == nil {
			out.ImageURL = base.ResolveReference(ref).String()
		}
	}
	if out.SiteName == "" {
		out.SiteName = base.Hostname()
	}

	out.Title = clamp(out.Title, 200)
	out.Description = clamp(out.Description, 400)
}

func attrs(z *html.Tokenizer, hasAttr bool) map[string]string {
	out := map[string]string{}
	for hasAttr {
		var key, val []byte
		key, val, hasAttr = z.TagAttr()
		out[strings.ToLower(string(key))] = string(val)
	}
	return out
}

func readMeta(attr map[string]string, out *Preview) {
	key := strings.ToLower(attr["property"])
	if key == "" {
		key = strings.ToLower(attr["name"])
	}

	content := strings.TrimSpace(attr["content"])
	if key == "" || content == "" {
		return
	}

	set := func(field *string, wins bool) {
		if *field == "" || wins {
			*field = content
		}
	}

	switch key {
	case "og:title":
		set(&out.Title, true)
	case "twitter:title":
		set(&out.Title, false)
	case "og:description":
		set(&out.Description, true)
	case "twitter:description", "description":
		set(&out.Description, false)
	case "og:image", "og:image:secure_url":
		set(&out.ImageURL, true)
	case "twitter:image":
		set(&out.ImageURL, false)
	case "og:site_name":
		set(&out.SiteName, true)
	case "og:url":
		// the canonical URL the page claims, which beats the one we landed on
		if content != "" {
			out.URL = content
		}
	}
}

func clamp(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
