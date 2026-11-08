package header_test

import (
	"io"
	"net/http"
	"testing"

	dpkg "github.com/rickb777/acceptable/v2/data"
	. "github.com/rickb777/acceptable/v2/header"
	"github.com/rickb777/acceptable/v2/offer"
	"github.com/rickb777/expect"
)

func TestMediaRange_String(t *testing.T) {
	ct := ParseContentType("text/html;charset=utf-8;level=1").AsMediaRange(0.5)

	// allow for the order of params to vary
	expect.String(ct.String()).ToContain(t, "text/html;")
	expect.String(ct.String()).ToContain(t, ";charset=utf-8;")
	expect.String(ct.String()).ToContain(t, ";level=1;")
	expect.String(ct.String()).ToContain(t, ";q=0.5")
}

func TestPrecedenceValues_String(t *testing.T) {
	vv := PrecedenceValues{{Value: "iso-8859-5", Quality: DefaultQuality}, {Value: "unicode-1-1", Quality: 0.8}}

	expect.String(vv.String()).ToBe(t, "iso-8859-5, unicode-1-1;q=0.8")
}

func TestOffer_String(t *testing.T) {
	p := func(_ io.Writer, _ *http.Request, _ dpkg.Data, chosen dpkg.Chosen) error {
		return nil
	}
	o := offer.Of(p, "text/html").With(nil, "en")

	expect.String(o.String()).ToBe(t, "Accept: text/html. Accept-Language: en")
}
