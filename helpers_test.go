package mockdb

import (
	"context"
	"reflect"
	"testing"

	"github.com/benpate/data/journal"
	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testInlineRecord stores its journal inline, as most models that embed journal.Journal do
type testInlineRecord struct {
	RecordID        string            `bson:"_id"`
	Name            string            `bson:"name,omitempty"`
	secret          string            `bson:"secret"`
	Tags            map[string]string `bson:"tags"`
	Untagged        string
	journal.Journal `bson:",inline"`
}

func (record testInlineRecord) ID() string {
	return record.RecordID
}

func (record testInlineRecord) GetPath(_ string) (any, bool) {
	return nil, false
}

func (record *testInlineRecord) SetPath(p string, _ any) error {
	return derp.Internal("data-mock.testInlineRecord", "Unsupported SetPath", p)
}

// TestFindField confirms which bson paths reach a field, including those inside an inline struct
func TestFindField(t *testing.T) {

	record := testInlineRecord{
		RecordID: "1",
		Name:     "Ada",
		secret:   "hidden",
		Tags:     map[string]string{"color": "blue"},
		Untagged: "plain",
		Journal:  journal.Journal{DeleteDate: 7},
	}

	value := reflect.ValueOf(record)

	// test looks up one path, and checks whether it is found and what it holds
	test := func(path string, found bool, want any) {
		t.Run(path, func(t *testing.T) {

			_, field, ok := findField(value.Type(), value, path)
			require.Equal(t, found, ok)

			if found {
				require.Equal(t, want, field.Interface())
			}
		})
	}

	// Fields found by their bson name, with or without tag options
	test("_id", true, "1")
	test("name", true, "Ada")

	// An inline struct's fields sit in the outer document, and the inline struct has no name of its own
	test("deleteDate", true, int64(7))
	test("journal.deleteDate", false, nil)

	// RULE: BSON stores no unexported or untagged field, and a path into a non-struct matches nothing
	test("secret", false, nil)
	test("Untagged", false, nil)
	test("tags.color", false, nil)
	test("name.first", false, nil)
	test("missing", false, nil)
	test("", false, nil)
}

// TestCollection_Load_InlineJournal confirms that criteria on an inline journal's fields match, as they do in MongoDB
func TestCollection_Load_InlineJournal(t *testing.T) {

	session, err := New().Session(context.Background())
	require.NoError(t, err)

	collection := session.Collection("Record")
	require.NoError(t, collection.Save(&testInlineRecord{RecordID: "1", Name: "Ada"}, "Created"))

	result := testInlineRecord{}
	require.NoError(t, collection.Load(exp.Equal("_id", "1").AndEqual("deleteDate", 0), &result))
	require.Equal(t, "Ada", result.Name)
	require.NotZero(t, result.CreateDate)

	err = collection.Load(exp.Equal("_id", "1").AndGreaterThan("deleteDate", 0), &result)
	require.True(t, derp.IsNotFound(err), "want NotFound, got %v", err)
}

func TestSplit(t *testing.T) {

	{
		first, last := split("Hello World")
		assert.Equal(t, "Hello World", first)
		assert.Equal(t, "", last)
	}

	{
		first, last := split("Hello.World")
		assert.Equal(t, "Hello", first)
		assert.Equal(t, "World", last)
	}

	{
		first, last := split("Hello.World.World.World")
		assert.Equal(t, "Hello", first)
		assert.Equal(t, "World.World.World", last)

		last2, last3 := split(last)
		assert.Equal(t, "World", last2)
		assert.Equal(t, "World.World", last3)

	}
}
