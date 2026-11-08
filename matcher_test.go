package acceptable_test

import (
	"flag"
	"net/http"
	"os"
	"testing"

	"github.com/rickb777/acceptable/v2"
	dpkg "github.com/rickb777/acceptable/v2/data"
	"github.com/rickb777/acceptable/v2/header"
	. "github.com/rickb777/acceptable/v2/headername"
	"github.com/rickb777/acceptable/v2/offer"
	"github.com/rickb777/expect"
)

func Test_should_return_wildcard_data_for_any_language(t *testing.T) {
	// Given ...
	a := offer.Of(offer.TXTProcessor(0), "text/test").With(someSliceData, "*")

	for _, lang := range []string{"en", "de"} {
		req, _ := http.NewRequest("GET", "/", nil)
		// this header means "anything but text/test"
		req.Header.Add(Accept, "text/test, */*")
		req.Header.Add(AcceptLanguage, string(lang))

		// When ...
		best := acceptable.BestRequestMatch(req, a)

		// Then ...
		expect.Value(best.Render).I(lang).Not().ToBeNil(t)
		best.Render = nil // because functions cannot be compared

		expect.Value(best.Data.Content(dpkg.Chosen{})).I(lang).ToBe(t, someSliceData)

		best.Data = nil // because functions cannot be compared
		expect.Value(best).I(lang).ToBe(t, &offer.Match{
			ContentType: header.ContentType{MediaType: "text/test"},
			Language:    lang,
			Charset:     "utf-8",
			Vary:        []string{Accept, AcceptLanguage},
		})
	}
}

func Test_should_match_subtype_wildcard1(t *testing.T) {
	// Given ...
	a := offer.Of(nil, "text/test")

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(Accept, "text/*") // <-- wildcard

	// When ...
	best := acceptable.BestRequestMatch(req, a)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/test"},
		Language:    "*",
		Charset:     "utf-8",
		Vary:        []string{Accept},
	})
}

func Test_should_match_subtype_wildcard2(t *testing.T) {
	// Given ...
	a := offer.Of(nil, "text/*") // <-- wildcard

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(Accept, "text/test")

	// When ...
	best := acceptable.BestRequestMatch(req, a)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/test"},
		Language:    "*",
		Charset:     "utf-8",
		Vary:        []string{Accept},
	})
}

func Test_should_match_language_when_offer_language_is_not_specified(t *testing.T) {
	// Given ...
	a := offer.Of(nil, "text/html")

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(Accept, "application/json, text/html")
	req.Header.Add(AcceptLanguage, "en, fr")
	req.Header.Add(AcceptCharset, "utf-8, iso-8859-1")

	// When ...
	best := acceptable.BestRequestMatch(req, a)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/html"},
		Language:    "en",
		Charset:     "utf-8",
		Vary:        []string{Accept, AcceptLanguage},
	})
}

func Test_should_match_language_wildcard_and_return_selected_language(t *testing.T) {
	// Given ...
	a := offer.Of(nil, "").With(nil, "en")
	b := offer.Of(nil, "").With(nil, "de")

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(AcceptLanguage, "*")

	// When ...
	best := acceptable.BestRequestMatch(req, a, b)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "application/octet-stream"},
		Language:    "en",
		Charset:     "utf-8",
		Vary:        []string{AcceptLanguage},
	})
}

func Test_should_select_language_of_first_matched_offer_when_no_language_matches(t *testing.T) {
	// Given ...
	a := offer.Of(nil, "text/csv").With(someSliceData, "es")
	b := offer.Of(nil, "text/html").With(someMapData, "en").With(someMapData, "pt")
	c := offer.Of(nil, "text/html").With(someMapData, "de")

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(Accept, "text/html")
	req.Header.Add(AcceptLanguage, "fr")

	// When ...
	best := acceptable.BestRequestMatch(req, a, b, c)

	// Then ...
	expect.Value(best.Data.Content(dpkg.Chosen{})).ToBe(t, someMapData)

	best.Data = nil // because functions cannot be compared
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/html"},
		Language:    "en",
		Charset:     "utf-8",
		Vary:        []string{Accept, AcceptLanguage},
	})
}

func Test_should_negotiate_a_default_processor(t *testing.T) {
	// Given ...
	wildcard := offer.Of(nil, "text/*")
	a := offer.Of(nil, "text/test")

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(Accept, "*/*")

	// When ...
	best := acceptable.BestRequestMatch(req, wildcard)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/plain"},
		Language:    "*",
		Charset:     "utf-8",
		Vary:        []string{Accept},
	})

	// And when ...
	best = acceptable.BestRequestMatch(req, a)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/test"},
		Language:    "*",
		Charset:     "utf-8",
		Vary:        []string{Accept},
	})
}

func Test_should_negotiate_one_of_the_processors(t *testing.T) {
	// Given ...
	a := offer.Of(nil, "text/a")
	b := offer.Of(nil, "text/b")

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Add(Accept, "text/a, text/b")

	// When ...
	best := acceptable.BestRequestMatch(req, a)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/a"},
		Language:    "*",
		Charset:     "utf-8",
		Vary:        []string{Accept},
	})

	// And when ...
	best = acceptable.BestRequestMatch(req, b)

	// Then ...
	expect.Value(best).ToBe(t, &offer.Match{
		ContentType: header.ContentType{MediaType: "text/b"},
		Language:    "*",
		Charset:     "utf-8",
		Vary:        []string{Accept},
	})
}

func TestMain(m *testing.M) {
	flag.Parse()
	//if testing.Verbose() {
	//	acceptable.Debug = func(m string, a ...any) { fmt.Printf(m, a...) }
	//}
	os.Exit(m.Run())
}

var someMapData = map[string]string{
	"hay":  "horses",
	"beef": "or mutton",
}

var someSliceData = []string{
	"hay is for horses",
	"beef or mutton",
}
