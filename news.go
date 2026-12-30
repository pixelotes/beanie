package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// news reads the Google News RSS feed: headlines with source and date, either
// the current top stories or the results for a query, and adds the address and
// the summary of each one (googlenews.go).

var newsLangRe = regexp.MustCompile(`^[a-z]{2}$`)

// newsDateRe finds Google's own date operators in a query.
var newsDateRe = regexp.MustCompile(`(?i)\b(when|after|before):`)

type rssFeed struct {
	Items []struct {
		Title   string `xml:"title"`
		Link    string `xml:"link"`
		PubDate string `xml:"pubDate"`
		Source  struct {
			Name string `xml:",chardata"`
			URL  string `xml:"url,attr"`
		} `xml:"source"`
	} `xml:"channel>item"`
}

func news(ctx context.Context, query, lang, country string, n, days int, details bool) (string, error) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" {
		lang = "es"
	}
	country = strings.ToUpper(strings.TrimSpace(country))
	if country == "" {
		country = map[string]string{"es": "ES", "en": "US", "pt": "BR", "fr": "FR", "de": "DE", "it": "IT"}[lang]
	}
	if !newsLangRe.MatchString(lang) || !newsLangRe.MatchString(strings.ToLower(country)) {
		return "", fmt.Errorf("lang y country deben ser códigos de dos letras (es, ES)")
	}

	params := url.Values{"hl": {lang}, "gl": {country}, "ceid": {country + ":" + lang}}
	query = strings.TrimSpace(query)
	recent := query != "" && days > 0 && !newsDateRe.MatchString(query)
	var feed *rssFeed
	var err error
	if recent {
		feed, err = newsFeed(ctx, fmt.Sprintf("%s when:%dd", query, days), params)
	} else {
		feed, err = newsFeed(ctx, query, params)
	}
	if err != nil {
		return "", err
	}
	note := ""
	if recent && len(feed.Items) == 0 {
		if feed, err = newsFeed(ctx, query, params); err != nil {
			return "", err
		}
		note = fmt.Sprintf(" (no hay ninguna de los últimos %d días; estas son anteriores)", days)
	}
	if len(feed.Items) == 0 {
		return "No hay noticias para esa búsqueda. Prueba con menos palabras.", nil
	}
	if len(feed.Items) > n {
		feed.Items = feed.Items[:n]
	}

	loc, err := time.LoadLocation(defaultTZ())
	if err != nil {
		loc = time.UTC
	}
	var b strings.Builder
	if query == "" {
		fmt.Fprintf(&b, "Titulares destacados (%s):\n", country)
	} else {
		fmt.Fprintf(&b, "Noticias sobre %q%s:\n", query, note)
	}
	more := make([]newsDetail, len(feed.Items))
	if details {
		links := make([]string, len(feed.Items))
		for i, it := range feed.Items {
			links[i] = strings.TrimSpace(it.Link)
		}
		more = newsDetails(ctx, links)
	}
	for i, it := range feed.Items {
		title := strings.TrimSpace(it.Title)
		// Google appends " - Source" to every title.
		if src := it.Source.Name; src != "" {
			title = strings.TrimSuffix(title, " - "+src)
		}
		fmt.Fprintf(&b, "%d. %s", i+1, title)
		var meta []string
		if it.Source.Name != "" {
			meta = append(meta, it.Source.Name)
		}
		if t, err := time.Parse(time.RFC1123, it.PubDate); err == nil {
			t = t.In(loc)
			meta = append(meta, fmt.Sprintf("%d %s %s", t.Day(), months[t.Month()-1][:3], t.Format("15:04")))
		}
		if len(meta) > 0 {
			fmt.Fprintf(&b, " — %s", strings.Join(meta, ", "))
		}
		b.WriteByte('\n')
		if details {
			link := more[i].url
			if link == "" {
				link = strings.TrimSpace(it.Link) // Google's own: long, but it opens in a browser
			}
			if link != "" {
				fmt.Fprintf(&b, "   %s\n", link)
			}
			if more[i].summary != "" {
				fmt.Fprintf(&b, "   %s\n", more[i].summary)
			}
		}
	}
	if details {
		b.WriteString("\nPara leer una noticia entera, usa web_fetch con su URL.")
	} else {
		b.WriteString("\nPara ampliar una noticia, búscala con web_search (título + medio).")
	}
	return b.String(), nil
}

func newsFeed(ctx context.Context, query string, params url.Values) (*rssFeed, error) {
	feedURL := "https://news.google.com/rss?" + params.Encode()
	if query != "" {
		feedURL = "https://news.google.com/rss/search?" + params.Encode() + "&q=" + url.QueryEscape(query)
	}
	resp, err := get(ctx, feedURL, browserUA, nil)
	if err != nil {
		return nil, err
	}
	var feed rssFeed
	if err := xml.Unmarshal(resp.body, &feed); err != nil {
		return nil, fmt.Errorf("respuesta de Google News no válida")
	}
	return &feed, nil
}
