package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestFrontPageKeepsEveryHeadlineWithItsLink(t *testing.T) {
	var cards strings.Builder
	for i := range 6 {
		fmt.Fprintf(&cards, `<article><a href="/n/%d"><img alt="foto"></a><header><h2><a href="/n/%d#x">Titular número %d de la portada</a></h2></header><p>Entradilla.</p></article>`, i, i, i)
	}
	page := `<html><body><header><a href="/login">Entrar</a></header><main>` + cards.String() + `</main></body></html>`
	_, text := htmlToText(parseHTML(page), "https://diario.example/portada", "")
	for i := range 6 {
		if want := fmt.Sprintf("## [Titular número %d de la portada](https://diario.example/n/%d)", i, i); !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Entrar") {
		t.Errorf("the site header should not appear:\n%s", text)
	}
	if _, plain := htmlToText(parseHTML(page), "https://diario.example/", "false"); strings.Contains(plain, "](") {
		t.Errorf("links=false should hide the links:\n%s", plain)
	}
}

func TestArticleWinsOverRelatedOnes(t *testing.T) {
	long := strings.Repeat("Un párrafo del texto principal con <a href='/otro'>un enlace</a> dentro. ", 30)
	page := `<html><body><main><article><h1>Noticia</h1><p>` + long + `</p></article>
<article><a href="/a">Relacionada A</a></article><article><a href="/b">Relacionada B</a></article></main></body></html>`
	_, text := htmlToText(parseHTML(page), "https://diario.example/", "")
	if !strings.Contains(text, "# Noticia") || strings.Contains(text, "Relacionada") || strings.Contains(text, "](") {
		t.Errorf("want only the main article, without links:\n%s", text)
	}
	if _, text = htmlToText(parseHTML(page), "https://diario.example/", "true"); !strings.Contains(text, "[un enlace](https://diario.example/otro)") {
		t.Errorf("links=true should show the links:\n%s", text)
	}
}

func TestLinksThatLeadNowhere(t *testing.T) {
	page := `<body><a href="#arriba">Subir</a> <a href="javascript:void(0)">Menú</a> <a href="mailto:a@b.c">Correo</a> <a href="//cdn.example/x">Otro [sitio]</a></body>`
	_, text := htmlToText(parseHTML(page), "https://example.com/", "true")
	if want := "Subir Menú Correo [Otro (sitio)](https://cdn.example/x)"; text != want {
		t.Errorf("got %q, want %q", text, want)
	}
}

func TestEmptyMainFallsBackToBody(t *testing.T) {
	page := `<body><main></main><div>` + strings.Repeat("Texto fuera de main. ", 20) + `</div></body>`
	if _, text := htmlToText(parseHTML(page), "https://example.com/", ""); !strings.Contains(text, "Texto fuera de main.") {
		t.Errorf("got %q", text)
	}
}

func TestGoogleNewsID(t *testing.T) {
	for link, want := range map[string]string{
		"https://news.google.com/rss/articles/CBMi_a-1?oc=5": "CBMi_a-1",
		"https://news.google.com/read/CBMi2?hl=es":           "CBMi2",
		"https://news.google.com/topstories":                 "",
		"https://news.google.com.evil.example/articles/CBMi": "",
		"https://www.abc.es/articles/CBMi":                   "",
	} {
		if got := googleNewsID(link); got != want {
			t.Errorf("googleNewsID(%q) = %q, want %q", link, got, want)
		}
	}
}

func TestParseGoogleNewsReply(t *testing.T) {
	reply := ")]}'\n\n" + `[["wrb.fr","Fbv4je","[\"garturlres\",\"https://www.abc.es/a?x\\u003d1\",1]",null,null,null,""],["di",22]]`
	if got, err := parseGoogleNewsReply([]byte(reply)); err != nil || got != "https://www.abc.es/a?x=1" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", ")]}'\n[[1]]", `[["wrb.fr","Fbv4je","[\"garturlres\",\"javascript:alert(1)\"]"]]`, `[["wrb.fr","Fbv4je",null]]`} {
		if got, err := parseGoogleNewsReply([]byte(bad)); err == nil {
			t.Errorf("%q should fail, got %q", bad, got)
		}
	}
}

func TestDescription(t *testing.T) {
	page := `<head><meta name="description" content="La corta"><meta property="og:description" content="La  &quot;buena&quot;"></head>`
	if got := description(parseHTML(page)); got != `La "buena"` {
		t.Errorf("got %q", got)
	}
	if got := description(parseHTML(`<head><title>x</title></head>`)); got != "" {
		t.Errorf("got %q", got)
	}
}
