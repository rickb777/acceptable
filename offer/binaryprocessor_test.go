package offer_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	dpkg "github.com/rickb777/acceptable/v2/data"
	"github.com/rickb777/acceptable/v2/offer"
	"github.com/rickb777/expect"
)

func TestBinaryShouldWriteResponseBody(t *testing.T) {
	names := []string{"Alice\n", "Bob\n", "Charles\n"}

	models := []struct {
		stuff    dpkg.Data
		expected string
	}{
		{dpkg.Of([]byte("Joe Bloggs")), "Joe Bloggs"},
		{dpkg.Lazy(func(dpkg.Chosen) (any, error) { return []byte("Joe Bloggs"), nil }), "Joe Bloggs"},
		{dpkg.Sequence(
			func(dpkg.Chosen) (any, error) {
				if len(names) == 0 {
					return nil, nil
				}
				n := []byte(names[0])
				names = names[1:]
				return n, nil
			}),
			"Alice\nBob\nCharles\n",
		},
		{dpkg.Of(strings.NewReader("Joe Bloggs")), "Joe Bloggs"},
		{dpkg.Of(&simpleReader{s: "Joe Bloggs"}), "Joe Bloggs"},
		{dpkg.Of(nil), ""},
		{nil, ""},
	}

	req := &http.Request{}
	p := offer.BinaryProcessor(0)

	for _, m := range models {
		w := httptest.NewRecorder()
		err := p(w, req, m.stuff, dpkg.Chosen{})
		expect.String(w.Body.String(), err).ToBe(t, m.expected)
	}
}

func TestBinaryShouldNotReturnError(t *testing.T) {
	w := httptest.NewRecorder()

	req := &http.Request{}
	p := offer.BinaryProcessor(0)

	err := p(w, req, nil, dpkg.Chosen{})

	expect.Error(err).Not().ToHaveOccurred(t)
}

type simpleReader struct {
	s string
}

func (s *simpleReader) Read(p []byte) (n int, err error) {
	l := len(s.s)
	if l == 0 {
		return 0, io.EOF
	}

	if l > len(p) {
		copy(p, s.s[:len(p)])
		s.s = s.s[len(p):]
		return len(p), nil
	}

	copy(p, s.s)
	s.s = ""
	return l, nil
}
