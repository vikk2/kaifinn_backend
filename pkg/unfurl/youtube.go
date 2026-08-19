package unfurl

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)



const oembedEndpoint = "https://www.youtube.com/oembed"

type oembedResponse struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	ThumbnailURL string `json:"thumbnail_url"`
	ProviderName string `json:"provider_name"`
}

func isYouTube(host string) bool {
	host = strings.ToLower(strings.TrimPrefix(host, "www."))
	switch host {
	case "youtube.com", "m.youtube.com", "music.youtube.com", "youtu.be":
		return true
	}
	return false
}


func youtubePreview(u *url.URL) (*Preview, bool) {
	if !isYouTube(u.Hostname()) {
		return nil, false
	}

	endpoint := oembedEndpoint + "?format=json&url=" + url.QueryEscape(u.String())

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer res.Body.Close()

	// a private, deleted or age-gated video answers 401/403/404 here
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, false
	}

	var data oembedResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 64*1024)).Decode(&data); err != nil {
		return nil, false
	}
	if data.Title == "" && data.ThumbnailURL == "" {
		return nil, false
	}

	site := data.ProviderName
	if site == "" {
		site = "YouTube"
	}

	return &Preview{
		URL:      u.String(),
		Title:    clamp(data.Title, 200),
		ImageURL: bestThumbnail(data.ThumbnailURL),
		SiteName: site,
		// oEmbed carries no description; the uploader is the useful line, and
		// nothing renders description today anyway
		Description: data.AuthorName,
	}, true
}

/// oEmbed hands back hqdefault.jpg — 480x360, which is 4:3 with black bars
/// baked in for a widescreen video. maxresdefault is the same frame at 1280x720
/// with no bars, but it does not exist for every video, so it is only used
/// once the host confirms it is there.
func bestThumbnail(thumb string) string {
	if thumb == "" || !strings.Contains(thumb, "/hqdefault.jpg") {
		return thumb
	}

	candidate := strings.Replace(thumb, "/hqdefault.jpg", "/maxresdefault.jpg", 1)

	req, err := http.NewRequest(http.MethodHead, candidate, nil)
	if err != nil {
		return thumb
	}
	req.Header.Set("User-Agent", userAgent)

	res, err := client.Do(req)
	if err != nil {
		return thumb
	}
	defer res.Body.Close()

	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return candidate
	}
	return thumb
}
