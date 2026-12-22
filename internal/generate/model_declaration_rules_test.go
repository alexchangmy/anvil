package generate

import (
	"fmt"
	"go/token"
	"go/types"
	"regexp"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/internal/querycore"
)

func TestModelDeclarationRules(t *testing.T) {
	t.Parallel()
	prefix := `package sample
import (
 "github.com/alexchangmy/anvil/database/codec"
 "github.com/alexchangmy/anvil/database/encrypted"
 "github.com/alexchangmy/anvil/attachments"
 "github.com/alexchangmy/anvil/model"
 "github.com/alexchangmy/anvil/temporal"
 "github.com/alexchangmy/anvil/value"
)
var _ codec.Codec[string]
var _ encrypted.Text
var _ attachments.Many[Account]
var _ model.ID[Account]
var _ temporal.Interval
var _ value.Nullable[string]
//anvil:enum
type State string
const Enabled State="enabled"
`
	cases := []struct{ name, fields, options, extra, want string }{
		{"redundant identity", "ID int", "identity=true", "", "identity=true is redundant; remove it"},
		{"retired table type", "ID int", "table-type=Fields", "", "unknown directive option table-type"},
		{"text role", "ID int; Name string `anvil:\"role=text\"`", "", "", "role=text is inferred from the field type; remove it"},
		{"number role", "ID int; Count int `anvil:\"role=number\"`", "", "", "role=number is inferred from the field type; remove it"},
		{"bool column role", "ID int; Flag value.Nullable[bool] `anvil:\"role=column\"`", "", "", "role=column is inferred from the field type; remove it"},
		{"input bool column role", "ID int; Flag bool `anvil:\"role=column,input=bool\"`", "", "func(Account) MutateFlag(v bool)(bool,error){return v,nil}", "role=column is inferred from the field type; remove it"},
		{"enum role", "ID int; State State `anvil:\"role=enum\"`", "", "", "role=enum is inferred from the field type; remove it"},
		{"values on a text field", "ID int; Name string `anvil:\"values=Enabled\"`", "", "", "values applies only to an enum field or a collection of enums"},
		{"values on a type without the enum directive", "ID int; Kind Plain `anvil:\"values=PlainOn\"`", "", "type Plain string\nconst PlainOn Plain=\"on\"", "mark the field's type with //anvil:enum, or remove the values option"},
		{"values on a slot", "ID int; Files attachments.Many[Account] `anvil:\"values=Enabled\"`", "", "", "values applies only to an enum field or a collection of enums"},
		{"json role", "ID int; Data value.JSON[string] `anvil:\"role=json\"`", "", "", "role=json is inferred from the field type; remove it"},
		{"interval role", "ID int; Duration temporal.Interval `anvil:\"role=interval\"`", "", "", "role=interval is inferred from the field type; remove it"},
		{"slot flag", "ID int; Files attachments.Many[Account] `anvil:\"slot\"`", "", "", "slot is inferred from the field type; remove it"},
		{"method name", "ID int; Name string `anvil:\"input=string,mutate=MutateName\"`", "", "func(Account) MutateName(v string)(string,error){return v,nil}", "mutate names the conventional method; remove it"},
		{"redundant member", "ID int; Name string `anvil:\"member=Name\"`", "", "", "member=Name is redundant; remove it"},
		{"hidden key", "ID int `anvil:\"member=none\"`", "", "", "member=none is redundant on the key; remove it"},
		{"key rename", "ID int `anvil:\"member=Other\"`", "", "", "member=Other is redundant without a Table method collision; remove it"},
		{"number key role", "ID int `anvil:\"member=ID,key-role=number\"`", "", "", "key-role=number is inferred from the key type; remove it"},
		{"text key role", "ID string `anvil:\"member=ID,key-role=text\"`", "", "", "key-role=text is inferred from the key type; remove it"},
		{"lookup key role", "ID model.ID[Account] `anvil:\"member=ID,key-role=lookup\"`", "", "", "key-role=lookup is inferred from the key type; remove it"},
		{"column name", "ID int; Name string `anvil:\"column=name\"`", "", "", "column=name is redundant; remove it"},
		{"duplicate SQL name", "ID int; Name string `anvil:\"column=id\"`", "", "", "column duplicates ID"},
		{"embedded", "ID int; Embedded", "", "type Embedded struct {Name string}", "embedded fields are not supported"},
		{"ignored embedded", "ID int; Embedded `anvil:\"-\"`", "", "type Embedded struct {Name string}", "embedded fields are not supported"},
		{"created default", "ID int; Created temporal.DateTime `anvil:\"role=created-at,default=database\"`", "", "", "managed timestamp roles cannot use default=database"},
		{"updated default", "ID int; Updated temporal.DateTime `anvil:\"role=updated-at,default=database\"`", "", "", "managed timestamp roles cannot use default=database"},
		{"deleted default", "ID int; Deleted value.Nullable[temporal.DateTime] `anvil:\"role=soft-delete,default=database\"`", "", "", "managed timestamp roles cannot use default=database"},
		{"missing updated", "ID int; Created temporal.DateTime `anvil:\"role=created-at\"`", "", "", "declare both role=created-at and role=updated-at"},
		{"missing created", "ID int; Updated temporal.DateTime `anvil:\"role=updated-at\"`", "", "", "declare both role=created-at and role=updated-at"},
		{"duplicate created", "ID int; First temporal.DateTime `anvil:\"role=created-at\"`; Second temporal.DateTime `anvil:\"role=created-at\"`", "", "", "timestamp role is already declared by First"},
		{"created name", "ID int; CreatedAt temporal.DateTime", "", "", "declare role=time for an ordinary time column"},
		{"updated name", "ID int; UpdatedAt value.Nullable[temporal.DateTime]", "", "", "declare role=time for an ordinary time column"},
		{"deleted name", "ID int; DeletedAt value.Nullable[temporal.DateTime]", "", "", "declare role=soft-delete on DeletedAt, or use softdeletes=none on the model"},
		{"noninstant convention", "ID int; CreatedAt string; UpdatedAt string", "", "", "use timestamps=none on the model"},
		{"noninstant deleted", "ID int; DeletedAt string", "", "", "use softdeletes=none on the model"},
		{"encrypted default", "ID int; Secret encrypted.Text `anvil:\"default=database\"`", "", "", "encrypted fields cannot have database defaults"},
		{"encrypted key default", "ID int `anvil:\"default=database\"`; Secret encrypted.Text", "", "", "encrypted fields require an application-assigned primary key"},
		{"table field shadow", "ID int; Table string", "", "", "field collides with the generated Table field; declare member=<Name>"},
		{"table method shadow", "ID int; Query string", "", "", "field collides with a promoted Table method; declare member=<Name>"},
		{"soft member collision", "ID int; Soft bool; Deleted value.Nullable[temporal.DateTime] `anvil:\"role=soft-delete\"`", "", "", "duplicate table member Soft"},
		{"input interface", "ID int; Name string `anvil:\"input=interface{}\"`", "", "", "mutator input must be concrete and non-null"},
		{"input nullable", "ID int; Name string `anvil:\"input=value.Nullable[string]\"`", "", "", "mutator input must be concrete and non-null"},
		{"pointer mutator", "ID int; Name string `anvil:\"input=string\"`", "", "func(*Account) MutateName(v string)(string,error){return v,nil}", "requires a value receiver"},
		{"orphan mutator", "ID int", "", "func(Account) MutateMissing(v string)(string,error){return v,nil}", "targets no persisted field"},
		{"ignored mutator", "ID int; Name string `anvil:\"-\"`", "", "func(Account) MutateName(v string)(string,error){return v,nil}", "targets no persisted field"},
		{"slot accessor", "ID int; Files attachments.Many[Account]", "", "func(Account) AccessFiles()(string,error){return \"\",nil}", "targets no persisted field"},
		{"pointer accessor", "ID int; Name string", "", "func(*Account) AccessName()(string,error){return \"\",nil}", "requires a value receiver"},
		{"accessor signature", "ID int; Name string", "", "func(Account) AccessName()(interface{},error){return nil,nil}", "requires signature () (Result, error) with a concrete result"},
		{"bool key", "ID bool", "", "", "unsupported primary key type bool"},
		{"float key", "ID float64", "", "", "unsupported primary key type float64"},
		{"codec column role", "ID int; Name string `anvil:\"role=column,codec=stringCodec\"`", "", "func stringCodec()codec.Codec[string]{return codec.String[string]()}", "role=column is implied by codec; remove it"},
		{"codec capability role", "ID int; Name string `anvil:\"role=text,codec=stringCodec\"`", "", "func stringCodec()codec.Codec[string]{return codec.String[string]()}", "codec selects a plain column; remove role=text"},
	}
	fixtures := newRejectionFixtures(t)
	location := regexp.MustCompile(`models.go:\d+:\d+: \[generate-declaration\] model Account`)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			source := prefix + "\n//anvil:model table=accounts var=Accounts key=ID " + tc.options + "\ntype Account struct{" + tc.fields + "}\n" + tc.extra
			dir := fixtures.fixture(t, source)
			_, err := generateFixture(t.Context(), Options{Dir: dir})
			if err == nil || !strings.Contains(err.Error(), tc.want) || !location.MatchString(err.Error()) {
				t.Fatalf("got %v; want source/model location and %s", err, tc.want)
			}
			requireDeclarationFinding(t, err)
			if len(generatedSnapshot(t, dir)) != 0 {
				t.Fatal("invalid model published output")
			}
		})
	}
}

func TestModelColumnLimit(t *testing.T) {
	t.Parallel()
	typ := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Account", nil), types.NewStruct(nil, nil), nil)
	d := modelDeclaration{name: "Account", typ: typ}
	for i := 0; i <= querycore.MaxExpressionNodes; i++ {
		f := types.NewVar(token.NoPos, nil, fmt.Sprintf("Field%d", i), types.Typ[types.Int])
		d.fields = append(d.fields, modelField{field: f, stored: f.Type()})
	}
	err := validateModel(&packageInput{fset: token.NewFileSet()}, &d)
	if err == nil || !strings.Contains(err.Error(), "persisted column count exceeds ORM declaration limit") {
		t.Fatalf("column bound: %v", err)
	}
}
