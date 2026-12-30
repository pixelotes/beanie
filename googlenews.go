package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Google News links do not point to the medium: the article page carries a
// signature, and with it an internal endpoint returns the real address. None
// of this is documented, so every step may fail and callers keep the headline.

const (
	newsReadLimit = 7 * time.Second // for all the links and summaries of one call
	newsParallel  = 5
	newsHeadBytes = 256 << 10 // the description of a page is in its <head>
	summaryChars  = 280
)

var (
	gnSignature = regexp.MustCompile(`data-n-a-sg="([^"]+)"`)
	gnTimestamp = regexp.MustCompile(`data-n-a-ts="(\d+)"`)
	gnID        = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

	errGoogleNews = errors.New("no se obtuvo la dirección del medio en Google News")
)

// googleNewsID returns the article id of a news.google.com link, or "".
func googleNewsID(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host != "news.google.com" {
		return ""
	}
	for _, prefix := range []string{"/rss/articles/", "/articles/", "/read/"} {
		if id, ok := strings.CutPrefix(u.Path, prefix); ok && gnID.MatchString(id) {
			return id
		}
	}
	return ""
}

func isGoogleNewsLink(rawURL string) bool { return googleNewsID(rawURL) != "" }

func resolveGoogleNews(ctx context.Context, link string) (string, error) {
	id := googleNewsID(link)
	if id == "" {
		return "", errGoogleNews
	}
	resp, err := get(ctx, "https://news.google.com/rss/articles/"+id, browserUA, nil)
	if err != nil {
		return "", err
	}
	sg, ts := gnSignature.FindSubmatch(resp.body), gnTimestamp.FindSubmatch(resp.body)
	if sg == nil || ts == nil {
		return "", errGoogleNews
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://news.google.com/_/DotsSplashUi/data/batchexecute",
		strings.NewReader(url.Values{"f.req": {googleNewsRequest(id, string(ts[1]), string(sg[1]))}}.Encode()))
	if err != nil {
		return "", err
	}
	resp, err = do(req, browserUA, map[string]string{"Content-Type": "application/x-www-form-urlencoded;charset=UTF-8"})
	if err != nil {
		return "", err
	}
	return parseGoogleNewsReply(resp.body)
}

func googleNewsRequest(id, ts, sg string) string {
	inner, _ := json.Marshal([]any{"garturlreq",
		[]any{[]any{"X", "X", []any{"X", "X"}, nil, nil, 1, 1, "US:en", nil, 1, nil, nil, nil, nil, nil, 0, 1},
			"X", "X", 1, []any{1, 1, 1}, 1, 1, nil, 0, 0, nil, 0},
		id, json.Number(ts), sg})
	outer, _ := json.Marshal([]any{[]any{[]any{"Fbv4je", string(inner)}}})
	return string(outer)
}

// parseGoogleNewsReply reads `)]}'` + [["wrb.fr","Fbv4je","[\"garturlres\",\"https://…\",1]",…],…].
func parseGoogleNewsReply(body []byte) (string, error) {
	for _, line := range strings.Split(string(body), "\n") {
		var rows [][]any
		if !strings.HasPrefix(line, "[[") || json.Unmarshal([]byte(line), &rows) != nil {
			continue
		}
		for _, row := range rows {
			if len(row) < 3 || row[1] != "Fbv4je" {
				continue
			}
			payload, _ := row[2].(string)
			var res []any
			if json.Unmarshal([]byte(payload), &res) != nil || len(res) < 2 {
				continue
			}
			target, _ := res[1].(string)
			if u, err := url.Parse(target); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
				return target, nil
			}
		}
	}
	return "", errGoogleNews
}

type newsDetail struct{ url, summary string }

// newsDetails finds the real address of each link and what the medium says the
// article is about. What fails or is too slow stays empty.
func newsDetails(ctx context.Context, links []string) []newsDetail {
	ctx, cancel := context.WithTimeout(ctx, newsReadLimit)
	defer cancel()
	out := make([]newsDetail, len(links))
	slots := make(chan struct{}, newsParallel)
	var wg sync.WaitGroup
	for i, link := range links {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				return
			}
			target, err := resolveGoogleNews(ctx, link)
			if err != nil {
				return
			}
			out[i].url = target
			out[i].summary, _ = pageSummary(ctx, target)
		}()
	}
	wg.Wait()
	return out
}

// pageSummary returns the description a page gives of itself.
func pageSummary(ctx context.Context, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := doLimit(req, browserUA, map[string]string{"Accept": "text/html,application/xhtml+xml"}, newsHeadBytes)
	if err != nil {
		return "", err
	}
	if ct := strings.ToLower(resp.contentType); ct != "" && !strings.Contains(ct, "html") {
		return "", fmt.Errorf("no es una página web")
	}
	return description(parseHTML(decodeBody(resp.body, resp.contentType))), nil
}

// description reads og:description, or the plain description when it is missing.
func description(doc *node) string {
	found := map[string]string{}
	var walk func(*node)
	walk = func(n *node) {
		if n.typ == elemNode && n.tag == "meta" {
			key := strings.ToLower(n.attr("property"))
			if key == "" {
				key = strings.ToLower(n.attr("name"))
			}
			if text := strings.Join(strings.Fields(n.attr("content")), " "); text != "" && found[key] == "" {
				found[key] = text
			}
		}
		for _, c := range n.children {
			walk(c)
		}
	}
	walk(doc)
	for _, key := range []string{"og:description", "description", "twitter:description"} {
		if found[key] != "" {
			return truncate(found[key], summaryChars)
		}
	}
	return ""
}
