package mutatorqueries_test

import "time"

import (
	"encoding/json"
	"strings"
	"testing"

	"anvil.test/consumer/linkqueries"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/attribution"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func TestORMReferencesPreserveStoredKeysAndCaptureOnlyProvenance(t *testing.T) {
	id, err := model.NewIDAt[mutatorqueries.Member](time.Now())
	if err != nil {
		t.Fatal(err)
	}
	member := mutatorqueries.Member{ID: id, Email: "private-email@example.test"}
	reference := mutatorqueries.MemberIdentity.ReferenceOf(member)
	var stored model.ID[mutatorqueries.Member] = reference.Key()
	if stored != id {
		t.Fatal("typed reference replaced stored ID")
	}
	identity, err := reference.Identity()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := mutatorqueries.MemberIdentity.Parse(identity)
	if err != nil || restored.Key() != id {
		t.Fatal("ORM identity round trip failed", err)
	}
	origin, err := (attribution.Origin{}).WithIdentity(identity)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := attribution.WithContext(t.Context(), origin)
	if err != nil {
		t.Fatal(err)
	}
	member.ID = model.ID[mutatorqueries.Member]{}
	captured, ok := attribution.FromContext(ctx).Model()
	if !ok || captured != identity {
		t.Fatal("attribution changed with model")
	}
	data, err := json.Marshal(origin)
	if err != nil || strings.Contains(string(data), member.Email) {
		t.Fatal("attribution copied unrelated model data", err)
	}
	group := linkqueries.Group{Code: " untouched "}
	natural, err := orm.IdentityOf(linkqueries.Groups.Table, linkqueries.Groups.Key()).ReferenceOf(group).Identity()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := orm.IdentityOf(linkqueries.Groups.Table, linkqueries.Groups.Key()).Parse(natural)
	var code linkqueries.GroupCode = decoded.Key()
	if err != nil || code != group.Code {
		t.Fatal("natural key changed", err)
	}
}
