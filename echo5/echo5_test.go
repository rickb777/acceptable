package echo5_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	. "github.com/rickb777/acceptable/v2/contenttype"
	dpkg "github.com/rickb777/acceptable/v2/data"
	"github.com/rickb777/acceptable/v2/echo5"
	"github.com/rickb777/acceptable/v2/header"
	. "github.com/rickb777/acceptable/v2/headername"
	"github.com/rickb777/acceptable/v2/offer"
	"github.com/rickb777/expect"
)

func TestBestRequestMatch_should_match_best_offer(t *testing.T) {
	// Given ...
	oa := offer.Of(offer.TXTProcessor(0), TextPlain).With("foo", "en")
	ob := offer.Of(offer.CSVProcessor(0), TextCSV).With("bar", "en")
	oc := offer.Of(offer.JSONProcessor(0), ApplicationJSON).With("hello", "en")
	od := offer.Of(offer.XMLProcessor(0, "x"), ApplicationXML).With("zzz", "en")
	oe := offer.Of(offer.BinaryProcessor(0), ApplicationBinary).With("10101", "en")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(Accept, "application/json, application/xml;q=0")
	w := httptest.NewRecorder()
	ec := e.NewContext(req, w)

	// When ...
	match := echo5.BestRequestMatch(ec, oa, ob, oc, od, oe)

	// Then ...
	expect.Value(match.Data.Content(dpkg.Chosen{Language: "en"})).ToBe(t, "hello")
	expect.Map(w.Header()).ToHaveLength(t, 0)
}

func TestRenderBestMatch_should_use_default_processor_if_no_accept_header(t *testing.T) {
	// Given ...
	oa := offer.Of(offer.TXTProcessor(0), "text/test").With("hello world", "*")
	ob := offer.Of(offer.TXTProcessor(0), TextPlain).With("hello world", "*")
	oc := offer.Of(offer.CSVProcessor(0), TextCSV).With("hello,world", "*")
	od := offer.Of(offer.XMLProcessor(0, "x"), ApplicationXML)
	oe := offer.Of(offer.BinaryProcessor(0), ApplicationBinary)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	ec := e.NewContext(req, w)
	//c.SetPath("/users/:email")
	//c.SetParamNames("email")
	//c.SetParamValues("jon@labstack.com")

	// When ...
	err := echo5.RenderBestMatch(ec, 200, "", oa, ob, oc, od, oe)

	// Then ...
	expect.Error(err).Not().ToHaveOccurred(t)
	expect.Number(w.Code).ToBe(t, 200)
	expect.Map(w.Header()).ToHaveLength(t, 1)
	expect.String(w.Header().Get(ContentType)).ToBe(t, "text/test;charset=utf-8")
}

func TestRenderBestMatch_should_give_JSON_response_for_ajax_requests(t *testing.T) {
	// Given ...
	oa := offer.JSON().With("foo", "en")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Add(XRequestedWith, header.XMLHttpRequest)
	w := httptest.NewRecorder()
	ec := e.NewContext(req, w)

	// When ...
	err := echo5.RenderBestMatch(ec, 201, "", oa)

	// Then ...
	expect.Error(err).Not().ToHaveOccurred(t)
	expect.Number(w.Code).ToBe(t, 201)
	expect.Map(w.HeaderMap).ToHaveLength(t, 2)
	expect.String(w.Header().Get(ContentType)).ToBe(t, "application/json")
	expect.String(w.Header().Get(ContentLanguage)).ToBe(t, "en")
}
