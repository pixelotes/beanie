package main

import (
	"context"
	"strings"
	"testing"
)

func TestTalosMetadata(t *testing.T) {
	// Tools Talos can call with query/lang/text/place carry examples; the
	// others only a category, so Talos is not drawn to a call it cannot make.
	want := map[string]struct {
		category string
		examples bool
	}{
		"web_fetch":        {"web", false},
		"web_search":       {"search", true},
		"news":             {"news", true},
		"search_wikipedia": {"encyclopedia", true},
		"fetch_wikipedia":  {"encyclopedia", false},
		"get_weather":      {"weather", true},
		"get_datetime":     {"time", true},
		"calculate":        {"calc", false},
	}
	for _, tool := range tools() {
		w, known := want[tool.Name]
		if !known {
			t.Errorf("%s: no expected talos metadata in this test", tool.Name)
			continue
		}
		meta, _ := tool.Meta["talos"].(map[string]any)
		_, hasExamples := meta["examples"]
		if meta["category"] != w.category || hasExamples != w.examples {
			t.Errorf("%s: _meta.talos = %v; want category %q, examples %v", tool.Name, meta, w.category, w.examples)
		}
		if strings.Contains(tool.Description, "[talos]") {
			t.Errorf("%s: routing data leaked into the description", tool.Name)
		}
	}
}

func TestTalosMetadataIsListed(t *testing.T) {
	s := NewServer("beanie", version, "", tools()...)
	out := string(s.handleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)))
	if !strings.Contains(out, `"_meta":{"talos":{"category":"news","examples":{"en":[`) {
		t.Errorf("tools/list has no _meta.talos for news: %.400s", out)
	}
}

func TestPlaceInText(t *testing.T) {
	for text, want := range map[string]string{
		"qué tiempo hace en Bilbao":                          "Bilbao",
		"¿Va a llover en Madrid mañana?":                     "Madrid",
		"what's the weather like in Seville?":                "Seville",
		"qué tiempo hace hoy":                                "",
		"necesito paraguas":                                  "",
		"qué tiempo hace en Palma de Mallorca pasado mañana": "Palma de Mallorca",
		"el tiempo en La Coruña este fin de semana":          "La Coruña",
		"va a llover en Sevilla para el sábado":              "Sevilla",
		"en Bilbao, ¿qué tiempo hace?":                       "Bilbao",
		"el tiempo en Valencia, Venezuela":                   "Valencia, Venezuela",
		"el tiempo en Madrid, mañana":                        "Madrid",
		"el tiempo de Valencia":                              "Valencia",
		"el tiempo de mañana":                                "",
		"previsión para Burgos":                              "Burgos",
		"el pronóstico para el fin de semana":                "",
		"va a llover en las próximas horas":                  "",
		"qué tiempo hace en casa":                            "",
		"weather in New York on Friday":                      "New York",
		"will it rain in London this weekend":                "London",
		"the forecast for the weekend":                       "",
		"weather the day after tomorrow":                     "",
	} {
		if got := placeInText(text); got != want {
			t.Errorf("placeInText(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestTalosArgumentFallbacks(t *testing.T) {
	// Talos never sends location or a guaranteed query: the handlers take
	// text, then place, before giving up.
	if got := firstOf(Args{"query": " ", "text": "recetas de lentejas"}, "query", "text"); got != "recetas de lentejas" {
		t.Errorf("firstOf: %q", got)
	}
}

func TestWeatherForTalosAsksForTheCity(t *testing.T) {
	// Talos shows this text as it comes: no error, in the user's language.
	for lang, want := range map[string]string{"es": "¿De qué ciudad?", "en": "Which city?", "": "¿De qué ciudad?"} {
		out, err := weatherForTalos(context.Background(), "va a llover mañana", "", lang, 3)
		if err != nil || !strings.HasPrefix(out, want) {
			t.Errorf("lang %q: %q, %v", lang, out, err)
		}
	}
}
