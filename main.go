// Beanie: a small MCP server for local models, standard library only.
// Tools: web_fetch, web_search, news, search_wikipedia, fetch_wikipedia,
// get_weather, get_datetime, calculate.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/pixelotes/beanie/calc"
)

// version is set at build time: -ldflags "-X main.version=4.1.0".
var version = "dev"

const startDesc = "Carácter desde el que seguir leyendo si la respuesta anterior se cortó. Por defecto 0."

func tools() []Tool {
	return withTalos([]Tool{
		newTool("web_fetch", "Leer página web",
			"Descarga una página web y devuelve su texto principal en Markdown. Úsala cuando el usuario dé una URL o para leer un resultado de web_search.",
			func(ctx context.Context, a Args) (string, error) {
				u, err := a.Require("url")
				if err != nil {
					return "", err
				}
				links := ""
				if v, ok := a["links"]; ok && v != nil {
					links = fmt.Sprint(a.Bool("links", false))
				}
				return webFetch(ctx, u, links, a.Int("start_index", 0))
			},
			required(str("url", "URL completa, con http:// o https://")),
			boolean("links", "Incluir los enlaces del texto. Por defecto, solo en portadas y listados."),
			num("start_index", startDesc)),

		newTool("web_search", "Buscar en la web",
			"Busca en internet y devuelve títulos, URLs y extractos del contenido de los resultados. Úsala para noticias, datos actuales o cualquier cosa que no sepas.",
			func(ctx context.Context, a Args) (string, error) {
				q := firstOf(a, "query", "text")
				if q == "" {
					return "", fmt.Errorf("falta el parámetro obligatorio %q", "query")
				}
				return webSearch(ctx, q, max(1, min(a.Int("max_results", 6), 10)), a.Bool("include_content", true))
			},
			required(str("query", "Términos de búsqueda")),
			str("text", "El mensaje del usuario tal cual; solo si no hay query."),
			num("max_results", "Número de resultados (1-10). Por defecto 6."),
			boolean("include_content", "Leer las 3 primeras páginas y adjuntar un extracto (DuckDuckGo y Jina; Exa y Tavily ya traen extractos). Por defecto true; false para una búsqueda rápida.")),

		newTool("news", "Noticias",
			"Noticias de actualidad con medio, fecha, enlace y resumen (Google News). Sin query devuelve las noticias destacadas del momento; con query, las noticias sobre ese tema. Úsala para cualquier pregunta sobre noticias o qué está pasando.",
			func(ctx context.Context, a Args) (string, error) {
				return news(ctx, a.String("query"), a.String("lang"), a.String("country"), max(1, min(a.Int("max_results", 8), 20)),
					max(0, min(a.Int("days", 7), 365)), a.Bool("details", true))
			},
			str("query", "Tema a buscar. Vacío para los titulares destacados."),
			str("lang", "Idioma (es, en, fr...). Por defecto es."),
			str("country", "País en dos letras (ES, MX, AR, US...). Por defecto el del idioma."),
			num("max_results", "Número de noticias (1-20). Por defecto 8."),
			num("days", "Con query, antigüedad máxima en días. Por defecto 7; 0 para no limitar."),
			boolean("details", "Añadir enlace y resumen. Por defecto true; false para una lista rápida de titulares.")),

		newTool("search_wikipedia", "Buscar en Wikipedia",
			"Busca artículos de Wikipedia y devuelve títulos con una descripción breve. Úsala antes de fetch_wikipedia si no conoces el título exacto.",
			func(ctx context.Context, a Args) (string, error) {
				q := firstOf(a, "query", "text")
				if q == "" {
					return "", fmt.Errorf("falta el parámetro obligatorio %q", "query")
				}
				return searchWikipedia(ctx, q, a.String("lang"))
			},
			required(str("query", "Qué buscar")),
			str("text", "El mensaje del usuario tal cual; solo si no hay query."),
			str("lang", "Código de idioma de Wikipedia (es, en, fr...). Por defecto es.")),

		newTool("fetch_wikipedia", "Leer artículo de Wikipedia",
			"Lee un artículo de Wikipedia. Sin section devuelve la introducción y la lista de secciones; con section, solo esa sección.",
			func(ctx context.Context, a Args) (string, error) {
				t, err := a.Require("title")
				if err != nil {
					return "", err
				}
				return fetchWikipedia(ctx, t, a.String("lang"), a.String("section"), a.Int("start_index", 0))
			},
			required(str("title", "Título exacto del artículo o su URL")),
			str("lang", "Código de idioma de Wikipedia (es, en, fr...). Por defecto es."),
			str("section", "Nombre (o parte) de la sección a leer; \"*\" para el artículo completo"),
			num("start_index", startDesc)),

		newTool("get_weather", "Consultar el tiempo",
			"Tiempo actual y previsión diaria de una ciudad (Open-Meteo).",
			func(ctx context.Context, a Args) (string, error) {
				loc, days := firstOf(a, "location"), a.Int("days", 3)
				if loc == "" && (firstOf(a, "text") != "" || firstOf(a, "place") != "") {
					return weatherForTalos(ctx, a.String("text"), firstOf(a, "place"), a.String("lang"), days)
				}
				return getWeather(ctx, loc, days)
			},
			required(str("location", "Ciudad, opcionalmente con país: \"Bilbao\" o \"Valencia, Venezuela\"")),
			num("days", "Días de previsión (1-7). Por defecto 3."),
			str("text", "El mensaje del usuario tal cual; solo si no hay location."),
			str("place", "El lugar habitual del usuario; solo si no hay location ni lo nombra el mensaje."),
			str("lang", "Idioma de los avisos cuando se usa text (es o en). Por defecto es.")),

		newTool("get_datetime", "Fecha y hora",
			"Fecha, hora y día de la semana actuales. Úsala siempre que la respuesta dependa de qué día es hoy (\"mañana\", \"este año\", edades, plazos).",
			func(_ context.Context, a Args) (string, error) {
				return getDatetime(a.String("timezone"))
			},
			str("timezone", fmt.Sprintf("Zona horaria IANA (ej. America/Mexico_City). Por defecto %s.", defaultTZ()))),

		newTool("calculate", "Calcular",
			"Calcula expresiones y resuelve ecuaciones de una incógnita. Ejemplos: \"2+2\", \"(3,5 × 4)^2\", \"sqrt(2)*17^3\", \"20% de 150\", \"150 + 10%\", \"sin(30°)\", \"log(8, 2)\", \"5!\", \"2x + 3 = 11\", \"x^2 - 5x + 6 = 0\", \"2^x = 1024\". Funciones: sqrt, abs, round(x, n), floor, ceil, sin/cos/tan (radianes, ° para grados), asin, ln, log, exp, min, max, mcd, mcm.",
			func(_ context.Context, a Args) (string, error) {
				e, err := a.Require("expression")
				if err != nil {
					return "", err
				}
				res, err := calc.Evaluate(e)
				if err != nil {
					return "", err
				}
				if strings.Contains(e, "=") {
					return res, nil
				}
				return e + " = " + res, nil
			},
			required(str("expression", "Expresión o ecuación"))),
	})
}

func main() {
	transport := flag.String("transport", envOr("MCP_TRANSPORT", "stdio"), "stdio | http")
	addr := flag.String("addr", envOr("MCP_ADDR", "127.0.0.1:8090"), "dirección de escucha en modo http")
	flag.Parse()

	s := NewServer("beanie", version,
		"Herramientas de consulta: web, noticias, Wikipedia, tiempo, fecha y cálculo. Usa calculate para cualquier operación numérica en lugar de calcular de cabeza.",
		tools()...)

	var err error
	switch *transport {
	case "http":
		err = s.ListenHTTP(*addr)
	case "stdio":
		err = s.ServeStdio()
	default:
		err = fmt.Errorf("transporte desconocido %q (usa stdio o http)", *transport)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
