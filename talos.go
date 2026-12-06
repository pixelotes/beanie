package main

import "strings"

// talosRoute is what Talos and Noctua need to route a message to a tool
// without a model: a category from a small closed set and example phrases in
// both languages (Talos's docs/EXTERNAL_SKILLS.md).
//
// Categories: search, news, encyclopedia, web, weather, time, calc.
//
// Tools whose required arguments Talos cannot fill (it sends only query,
// lang, text and place) get a category and no examples: examples would make
// Talos pick a tool it can only call wrongly.
type talosRoute struct {
	category string
	es, en   []string
}

var talosRoutes = map[string]talosRoute{
	"web_fetch": {"web", nil, nil},
	"web_search": {
		"search",
		[]string{
			"busca en internet recetas de lentejas",
			"búscame información sobre el telescopio James Webb",
			"busca en la web qué es la computación cuántica",
			"encuentra en internet el horario del museo del Prado",
			"busca online opiniones del último iPhone",
			"mira en internet cómo se cambia una rueda",
			"busca en google el precio de la luz",
			"busca en la red tutoriales de Rust",
			"investiga en internet sobre la dieta mediterránea",
			"búscalo en internet",
		},
		[]string{
			"search the web for lentil recipes",
			"look up information about the James Webb telescope",
			"search online what quantum computing is",
			"find the Prado museum opening hours online",
			"search the internet for reviews of the latest iPhone",
			"look up how to change a tyre",
			"google the price of electricity",
			"search the web for Rust tutorials",
			"research the Mediterranean diet online",
			"look it up on the internet",
		},
	},
	"news": {
		"news",
		[]string{
			"qué noticias hay hoy",
			"dime las últimas noticias",
			"noticias sobre inteligencia artificial",
			"busca noticias de tecnología",
			"titulares de hoy",
			"últimas noticias de deportes",
			"qué pasa en el mundo hoy",
			"noticias recientes sobre España",
			"dime noticias de ciencia",
			"novedades de hoy",
		},
		[]string{
			"what is in the news today",
			"tell me the latest news",
			"news about artificial intelligence",
			"search news on technology",
			"today's headlines",
			"latest sports news",
			"what is happening in the world today",
			"recent news about Spain",
			"tell me science news",
			"what's new today",
		},
	},
	"search_wikipedia": {
		"encyclopedia",
		[]string{
			"busca en la wikipedia sobre la revolución francesa",
			"qué artículos hay en wikipedia de agujeros negros",
			"busca en wikipedia de Cervantes",
			"mira en la wikipedia sobre el Imperio romano",
			"artículos de wikipedia sobre la fotosíntesis",
			"busca en la enciclopedia sobre volcanes",
			"qué dice la wikipedia de Marie Curie",
			"encuentra en wikipedia sobre la segunda guerra mundial",
		},
		[]string{
			"search wikipedia about the French revolution",
			"find wikipedia articles on black holes",
			"search wikipedia for Cervantes",
			"look up the Roman Empire on wikipedia",
			"wikipedia articles about photosynthesis",
			"search the encyclopedia for volcanoes",
			"what does wikipedia say about Marie Curie",
			"find wikipedia articles on the second world war",
		},
	},
	"fetch_wikipedia": {"encyclopedia", nil, nil},
	"get_weather": {
		"weather",
		[]string{
			"qué tiempo hace en Bilbao",
			"qué tiempo va a hacer mañana",
			"va a llover en Madrid",
			"dime el tiempo en Sevilla",
			"previsión del tiempo para esta semana",
			"hace frío en Burgos",
			"qué temperatura hace en Valencia",
			"cómo está el tiempo hoy",
			"necesito paraguas mañana",
			"el pronóstico para el fin de semana",
		},
		[]string{
			"what's the weather like in Bilbao",
			"what will the weather be tomorrow",
			"is it going to rain in Madrid",
			"tell me the weather in Seville",
			"weather forecast for this week",
			"is it cold in Burgos",
			"what's the temperature in Valencia",
			"how is the weather today",
			"do I need an umbrella tomorrow",
			"the forecast for the weekend",
		},
	},
	"get_datetime": {
		"time",
		[]string{
			"qué hora es",
			"qué día es hoy",
			"a qué fecha estamos",
			"en qué día de la semana estamos",
			"dime la fecha de hoy",
			"qué hora tienes",
		},
		[]string{
			"what time is it",
			"what day is it today",
			"what's the date today",
			"what day of the week is it",
			"tell me today's date",
			"do you have the time",
		},
	},
	"calculate": {"calc", nil, nil},
}

// withTalos attaches each tool's route as `_meta.talos`, the field MCP keeps
// for data clients do not show a model: the description stays what the model
// reads, at no cost in tokens.
func withTalos(tools []Tool) []Tool {
	for i := range tools {
		r, ok := talosRoutes[tools[i].Name]
		if !ok {
			continue
		}
		meta := map[string]any{"category": r.category}
		if len(r.es) > 0 || len(r.en) > 0 {
			meta["examples"] = map[string][]string{"es": r.es, "en": r.en}
		}
		if tools[i].Meta == nil {
			tools[i].Meta = map[string]any{}
		}
		tools[i].Meta["talos"] = meta
	}
	return tools
}

// firstOf returns the first non-blank argument, trimmed: the argument a model
// sends, then the ones Talos sends in its place.
func firstOf(a Args, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(a.String(k)); v != "" {
			return v
		}
	}
	return ""
}

// placeInText reads the place a weather question names: what follows the last
// " en " / " in " ("qué tiempo hace en Bilbao" → "Bilbao"), without trailing
// punctuation or a trailing time word. Empty when the text names none.
func placeInText(text string) string {
	lower := strings.ToLower(text)
	pos, size := -1, 0
	for _, m := range []string{" en ", " in "} {
		if i := strings.LastIndex(lower, m); i > pos {
			pos, size = i, len(m)
		}
	}
	if pos < 0 {
		return ""
	}
	place := strings.Trim(text[pos+size:], " ¿?¡!.,;")
	for _, tail := range []string{" hoy", " mañana", " ahora", " today", " tomorrow", " now"} {
		if strings.HasSuffix(strings.ToLower(place), tail) {
			place = strings.TrimSpace(place[:len(place)-len(tail)])
		}
	}
	return place
}
