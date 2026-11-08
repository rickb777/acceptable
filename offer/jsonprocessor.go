package offer

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/rickb777/acceptable/v2/contenttype"
	dpkg "github.com/rickb777/acceptable/v2/data"
	"github.com/rickb777/acceptable/v2/internal"
)

// JSON constructs a JSON Offer easily.
// The response will use gzip compression (see [GZIPLevel]) when the client requests it.
func JSON(indent ...string) Offer {
	return Of(JSONProcessor(GZIPLevel, indent...), contenttype.ApplicationJSON)
}

// JSONProcessor creates a new processor for JSON with a specified indentation. This converts
// a data item (or a sequence of data items) into JSON using the standard Go encoder.
//
// When writing a sequence of items, the overall result is a JSON array starting with "["
// and ending with "]", including commas where necessary.
//
// The optional indent argument is a string usually of zero or more space characters.
func JSONProcessor(gzipLevel int, indent ...string) Processor {
	return GZIPProcessor(gzipLevel, jsonProcessor(indent...))
}

func jsonProcessor(indent ...string) Processor {
	in := ""
	if len(indent) > 0 {
		in = indent[0]
	}

	return func(w io.Writer, _ *http.Request, data dpkg.Data, chosen dpkg.Chosen) (err error) {
		p := internal.EnsureNewline(w)

		enc := NewJSONEncoder(p)

		item, more, err := data.Content(chosen)
		if err != nil {
			return err
		}

		var newline, comma []byte
		if len(in) > 0 {
			newline = []byte{'\n'}
		}

		prefix := ""
		if more {
			prefix = in
			comma = []byte{','}
			p.Write([]byte{'['})
			p.Write(newline)
		}

		enc.SetIndent(prefix, in)

		err = enc.Encode(item)
		if err != nil {
			return err
		}

		stillMore := more
		for stillMore {
			p.Write(comma)
			p.Write(newline)

			item, stillMore, err = data.Content(chosen)
			if err != nil {
				return err
			}

			err = enc.Encode(item)
			if err != nil {
				return err
			}
		}

		if more {
			p.Write(newline)
			p.Write([]byte{']'})
		}

		return p.FinalNewline()
	}
}

// JSONEncoder summarises the key methods of the standard JSON encoder.
type JSONEncoder interface {
	SetIndent(string, string)
	Encode(any) error
}

// NewJSONEncoder is a pluggable JSON encoder, initialised with the standard library implementation.
var NewJSONEncoder = func(w io.Writer) JSONEncoder { return json.NewEncoder(w) }
