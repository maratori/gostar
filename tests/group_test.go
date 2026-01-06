package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valyala/bytebufferpool"

	. "github.com/delaneyj/gostar/elements"
)

func TestGrouper_Render(t *testing.T) {
	group := Group(
		Text("foo"),
		If(false, Text("nope")),
		Text("bar"),
	)

	buf := bytebufferpool.Get()
	defer bytebufferpool.Put(buf)
	var err error
	require.NotPanics(t, func() {
		err = group.Render(buf)
	})
	require.NoError(t, err)
	assert.Equal(t, "foobar", buf.String())
}

func TestJoin(t *testing.T) {
	type ExpectedResult struct {
		Expected string
		Actual   ElementRenderer
	}

	expectedResults := []ExpectedResult{
		{
			Expected: "",
			Actual:   Join(nil),
		},
		{
			Expected: "",
			Actual:   Join(nil, nil),
		},
		{
			Expected: "",
			Actual:   Join(nil, nil, nil),
		},
		{
			Expected: "foo",
			Actual:   Join(nil, Text("foo")),
		},
		{
			Expected: "foo",
			Actual:   Join(nil, nil, Text("foo")),
		},
		{
			Expected: "foo",
			Actual:   Join(nil, Text("foo"), nil),
		},
		{
			Expected: "foo",
			Actual:   Join(nil, nil, Text("foo"), nil),
		},
		{
			Expected: "foobar",
			Actual:   Join(nil, Text("foo"), Text("bar")),
		},
		{
			Expected: "foobar",
			Actual:   Join(nil, nil, Text("foo"), Text("bar")),
		},
		{
			Expected: "foobar",
			Actual:   Join(nil, Text("foo"), nil, Text("bar")),
		},
		{
			Expected: "foobar",
			Actual:   Join(nil, Text("foo"), Text("bar"), nil),
		},
		{
			Expected: "foobar",
			Actual:   Join(nil, nil, Text("foo"), nil, Text("bar"), nil),
		},
		{
			Expected: "foobarbaz",
			Actual:   Join(nil, Text("foo"), Text("bar"), Text("baz")),
		},

		{
			Expected: "",
			Actual:   Join(Text("-")),
		},
		{
			Expected: "",
			Actual:   Join(Text("-"), nil),
		},
		{
			Expected: "",
			Actual:   Join(Text("-"), nil, nil),
		},
		{
			Expected: "foo",
			Actual:   Join(Text("-"), Text("foo")),
		},
		{
			Expected: "foo",
			Actual:   Join(Text("-"), nil, Text("foo")),
		},
		{
			Expected: "foo",
			Actual:   Join(Text("-"), Text("foo"), nil),
		},
		{
			Expected: "foo",
			Actual:   Join(Text("-"), nil, Text("foo"), nil),
		},
		{
			Expected: "foo-bar",
			Actual:   Join(Text("-"), Text("foo"), Text("bar")),
		},
		{
			Expected: "foo-bar",
			Actual:   Join(Text("-"), nil, Text("foo"), Text("bar")),
		},
		{
			Expected: "foo-bar",
			Actual:   Join(Text("-"), Text("foo"), nil, Text("bar")),
		},
		{
			Expected: "foo-bar",
			Actual:   Join(Text("-"), Text("foo"), Text("bar"), nil),
		},
		{
			Expected: "foo-bar",
			Actual:   Join(Text("-"), nil, Text("foo"), nil, Text("bar"), nil),
		},
		{
			Expected: "foo-bar-baz",
			Actual:   Join(Text("-"), Text("foo"), Text("bar"), Text("baz")),
		},
		{
			Expected: "foo-bar-baz",
			Actual:   Group(Text("foo"), Text("bar"), Text("baz")).WithSeparator(Text("-")),
		},
	}

	for _, expectedResult := range expectedResults {
		buf := bytebufferpool.Get()
		e := expectedResult.Expected
		err := expectedResult.Actual.Render(buf)
		assert.NoError(t, err)
		a := buf.String()
		assert.Equal(t, e, a)
		bytebufferpool.Put(buf)
	}
}
