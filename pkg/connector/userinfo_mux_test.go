package connector

import (
	"encoding/json"
	"slices"
	"testing"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
	"go.mau.fi/mautrix-meta/pkg/messagix/types"
	"go.mau.fi/mautrix-meta/pkg/metaid"
)

func TestContactRowProfileFields(t *testing.T) {
	contact := &table.LSDeleteThenInsertContact{Id: 1001, Name: "Alice Example", Username: "alice.example",
		PhoneNumber: 16135550101, EmailAddress: "alice@example.com", WorkCompanyName: "Example Co", WorkJobTitle: "Engineer"}
	ig := &MetaClient{LoginMeta: &metaid.UserLoginMetadata{Platform: types.Instagram}}
	got := ig.contactIdentifiers(contact)
	want := []string{"instagram:alice.example", "tel:+16135550101", "mailto:alice@example.com"}
	if !slices.Equal(got, want) {
		t.Fatalf("identifiers = %v, want %v", got, want)
	}
	fb := &MetaClient{LoginMeta: &metaid.UserLoginMetadata{Platform: types.Facebook}}
	if got := fb.contactIdentifiers(&table.LSDeleteThenInsertContact{SecondaryName: "bob"}); !slices.Equal(got, []string{"facebook:bob"}) {
		t.Fatalf("facebook identifiers = %v", got)
	}
	if got := fb.contactIdentifiers(&table.LSDeleteThenInsertContact{}); got != nil {
		t.Fatalf("empty row identifiers = %v, want nil so earlier identifiers stay", got)
	}
	friend := &table.LSVerifyContactRowExists{ContactId: 1002, Name: "Bob Example", ContactViewerRelationship: table.FACEBOOK_FRIEND}
	if got := fb.contactIdentifiers(friend); !slices.Equal(got, []string{"facebook-degree:1"}) {
		t.Fatalf("friend identifiers = %v", got)
	}
	igFriend := &table.LSDeleteThenInsertContact{Id: 1003, ContactViewerRelationship: table.FACEBOOK_FRIEND}
	if got := ig.contactIdentifiers(igFriend); got != nil {
		t.Fatalf("instagram friend identifiers = %v, want nil", got)
	}
	ep := contactExtraProfile(contact)
	var fields map[string]string
	if err := json.Unmarshal(ep["io.most.profile"], &fields); err != nil {
		t.Fatal(err)
	}
	if fields["company"] != "Example Co" || fields["title"] != "Engineer" {
		t.Fatalf("profile = %v", fields)
	}
	if contactExtraProfile(&table.LSDeleteThenInsertContact{Name: "Bob"}) != nil {
		t.Fatal("a row without work fields should not set a profile")
	}
}
