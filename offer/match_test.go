package offer_test

import (
	"fmt"
	"net/http/httptest"
	"testing"

	dpkg "github.com/rickb777/acceptable/v2/data"
	"github.com/rickb777/acceptable/v2/header"
	. "github.com/rickb777/acceptable/v2/headername"
	"github.com/rickb777/acceptable/v2/offer"
	"github.com/rickb777/expect"
)

func TestApplyHeaders(t *testing.T) {
	// Given ...
	cases := []struct {
		str  string
		m    offer.Match
		hdrs map[string]string
		utf8 bool
	}{
		{
			str: "text/test; charset=windows-1252; lang=en vary=[Accept Accept-Language]",
			m: offer.Match{
				ContentType: header.ContentType{MediaType: "text/test"},
				Language:    "en",
				Charset:     "windows-1252",
				Data:        dpkg.Of("data"),
				Vary:        []string{Accept, AcceptLanguage},
				Render:      offer.TXTProcessor(0),
			},
			hdrs: map[string]string{
				ContentType:     "text/test;charset=windows-1252",
				ContentLanguage: "en",
				Vary:            "Accept, Accept-Language",
			},
			utf8: false,
		},
		{
			str: "application/xhtml+xml; charset=utf-8; lang=fr vary=[Accept Accept-Language]; no data; no renderer; not accepted",
			m: offer.Match{
				ContentType:        header.ContentType{MediaType: "application/xhtml+xml"},
				Language:           "fr",
				Charset:            "utf-8",
				Vary:               []string{Accept, AcceptLanguage},
				StatusCodeOverride: 400,
			},
			hdrs: map[string]string{
				ContentType:     "application/xhtml+xml",
				ContentLanguage: "fr",
				Vary:            "Accept, Accept-Language",
			},
			utf8: true,
		},
		{
			str: "image/png; charset=utf-8; lang=fr vary=[Accept]; no data; no renderer; not accepted",
			m: offer.Match{
				ContentType:        header.ContentType{MediaType: "image/png"},
				Language:           "fr",
				Charset:            "utf-8",
				Vary:               []string{Accept},
				StatusCodeOverride: 400,
			},
			hdrs: map[string]string{
				ContentType: "image/png",
				Vary:        Accept,
			},
			utf8: true,
		},
		{
			str: "text/plain; charset=utf-8; lang=fr vary=[]; no data; no renderer; not accepted",
			m: offer.Match{
				ContentType:        header.ContentType{MediaType: "text/plain"},
				Language:           "fr",
				Charset:            "utf-8",
				Vary:               nil,
				StatusCodeOverride: 400,
			},
			hdrs: map[string]string{
				ContentType:     "text/plain;charset=utf-8",
				ContentLanguage: "fr",
			},
			utf8: true,
		},
		{
			str: "application/octet-stream; charset=utf-8; lang=fr vary=[]; no data; no renderer",
			m: offer.Match{
				ContentType: header.ContentType{MediaType: "application/octet-stream"},
				Language:    "fr",
				Charset:     "utf-8",
				Vary:        nil,
			},
			hdrs: map[string]string{
				ContentType: "application/octet-stream",
			},
			utf8: true,
		},
	}

	for i, c := range cases {
		rec := httptest.NewRecorder()

		// When ...
		w := c.m.ApplyHeaders(rec)

		// Then ...
		info := fmt.Sprintf("%d:%s", i, c.m)
		expect.String(c.m.String()).I(info).ToBe(t, c.str)
		if c.utf8 {
			expect.Value(w).I(info).ToBe(t, rec)
		}
		expect.Map(rec.HeaderMap).I(info).ToHaveLength(t, len(c.hdrs))
		for h, v := range c.hdrs {
			expect.String(rec.Header().Get(h)).I(info).ToBe(t, v)
		}
	}
}
