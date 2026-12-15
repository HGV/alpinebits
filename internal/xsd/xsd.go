// Package xsd validates XML against an XSD schema using helium, a pure Go
// implementation of libxml2. Only the version packages import it.
package xsd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/lestrrat-go/helium"
	hxsd "github.com/lestrrat-go/helium/xsd"
)

// parser keeps helium's defaults for untrusted input: external entities and
// DTDs are not loaded, the network and the file system are unreachable, and
// entity expansion is capped. SubstituteEntities must stay off, or entities in
// requests get expanded into the document.
var parser = helium.NewParser()

// ErrDTD rejects documents with a document type declaration. AlpineBits
// messages have none; helium leaves the references to entities it does not
// load in the document, where they would pass as empty text.
var ErrDTD = errors.New("DOCTYPE not allowed")

// ValidationError holds the individual schema violations of a document.
type ValidationError struct {
	Errors []error
}

func (e *ValidationError) Error() string {
	msgs := make([]string, len(e.Errors))
	for i, err := range e.Errors {
		msgs[i] = err.Error()
	}
	return strings.Join(msgs, "\n")
}

// violation is a single schema violation, worded without helium's
// "file:line: Schemas validity error :" prefix.
type violation struct{ *hxsd.ValidationError }

func (v violation) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "line %d: Element '%s'", v.Line, v.Element)
	if v.AttributeName != "" {
		fmt.Fprintf(&b, ", attribute '%s'", v.AttributeName)
	}
	b.WriteString(": ")
	b.WriteString(strings.TrimSpace(v.Message))
	return b.String()
}

func (v violation) Unwrap() error { return v.ValidationError }

// collector gathers the violations a Validate call reports. A Validator closes
// its handler after each call, so every call needs its own.
type collector struct{ errs []error }

func (c *collector) Handle(_ context.Context, err error) {
	var ve *hxsd.ValidationError
	if errors.As(err, &ve) {
		c.errs = append(c.errs, violation{ve})
		return
	}
	if l, ok := err.(helium.ErrorLeveler); ok && l.ErrorLevel() < helium.ErrorLevelError {
		return
	}
	c.errs = append(c.errs, err)
}

// Schema is a parsed XSD schema. It is safe for concurrent use.
type Schema struct {
	xsd *hxsd.Schema
}

// Parse parses an XSD schema. The schema cannot include or import other
// schema files, and documents cannot point to their own with
// xsi:schemaLocation.
func Parse(b []byte) (*Schema, error) {
	ctx := context.Background()
	doc, err := parser.Parse(ctx, b)
	if err != nil {
		return nil, err
	}
	s, err := hxsd.NewCompiler().Compile(ctx, doc)
	if err != nil {
		return nil, err
	}
	return &Schema{xsd: s}, nil
}

// MustParse is like Parse but panics on error.
func MustParse(b []byte) *Schema {
	s, err := Parse(b)
	if err != nil {
		panic("alpinebits: parse schema: " + err.Error())
	}
	return s
}

// Validate checks doc against the schema. Schema violations are returned as
// *ValidationError, a document type declaration as ErrDTD and parse errors as
// is.
func (s *Schema) Validate(doc []byte) error {
	ctx := context.Background()
	d, err := parser.Parse(ctx, doc)
	if err != nil {
		return err
	}
	if d.IntSubset() != nil || d.ExtSubset() != nil {
		return ErrDTD
	}
	c := &collector{}
	err = hxsd.NewValidator(s.xsd).ErrorHandler(c).Validate(ctx, d)
	if errors.Is(err, hxsd.ErrValidationFailed) {
		if len(c.errs) == 0 {
			c.errs = []error{err}
		}
		return &ValidationError{Errors: c.errs}
	}
	return err
}
