package modelmeta

import (
	"strings"
	"testing"
)

func TestModelTagStorageAndDeclaration(t *testing.T) {
	got, err := ParseModelTag(`json:"name" anvil:"column=label,default=database,role=text,input=Name,mutate=normalize,codec=nameCodec,member=Label"`)
	if err != nil {
		t.Fatal(err)
	}
	if got.StorageTag() != "column=label,default=database" || got.Role != "text" || got.Input != "Name" || got.Mutate != "normalize" || got.Codec != "nameCodec" || got.Member != "Label" {
		t.Fatalf("wrong parsed tag: %+v", got)
	}
	for _, raw := range []string{"", `json:"name"`, `anvil:"slot"`, `anvil:"member=none"`, `anvil:"-"`, `anvil:"key-role=primary,member=ID"`} {
		if _, err := ParseModelTag(raw); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
	}
	tags, err := ParseTags(`anvil:"role=text"`)
	if err != nil || tags["anvil"] != "role=text" {
		t.Fatal("ordinary tag parser must retain generator options", tags, err)
	}
}
func TestModelTagRejections(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{`anvil:""`, "anvil tag cannot be empty"},
		{`anvil:"role=text,"`, "empty anvil option"},
		{`anvil:"-,role=text"`, "- must be the only anvil option"},
		{`anvil:"role=text,role=column"`, "duplicate anvil option role"},
		{`anvil:"slot=files"`, "slot is a bare flag, not slot=<name>"},
		{`anvil:"wat=x"`, "unknown anvil option wat"},
		{`anvil:"role"`, "anvil option requires key=value: role"},
		{`anvil:"role="`, "anvil option requires key=value: role"},
		{`anvil:"column=a-b"`, "column requires a SQL identifier"},
		{`anvil:"default=go"`, "default requires database"},
		{`anvil:"role=numeric"`, "unknown role numeric"},
		{`anvil:"key-role=other"`, "unknown key-role other"},
		{`anvil:"codec=foo()"`, "codec requires a named function"},
		{`anvil:"mutate=foo()"`, "mutate requires a named function"},
		{`anvil:"member=-"`, "member requires a Go identifier or none"},
		{`anvil:"member=_"`, "member requires a Go identifier or none"},
		{`anvil:"mutate=foo"`, "mutate requires input"},
		{`anvil:"values="`, "anvil option requires key=value: values"},
		{`anvil:"values=A||B"`, "values requires enum case names separated by |"},
		{`anvil:"values=A|B-C"`, "values requires enum case names separated by |"},
		{`anvil:"values=A|B|A"`, "values names A twice"},
		{`anvil:"values=A,values=B"`, "duplicate anvil option values"},
		{`anvil:"role=text`, "malformed quoted struct tag"},
		{`anvil:"role=text" anvil:"role=column"`, "duplicate struct tag namespace anvil"},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			_, err := ParseModelTag(tc.raw)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v; want %s", err, tc.want)
			}
		})
	}
	for _, key := range []string{"anvl", "anvel", "anvill", "anvi", "anvli", "Anvil", "xnvil", "aanvil", "anvil_model", "anvil-table", "anvil.ui", "anvil_ui"} {
		_, err := ParseModelTag(key + `:"column=name"`)
		if err == nil || !strings.Contains(err.Error(), "use anvil") {
			t.Errorf("near miss %s: %v", key, err)
		}
	}
	for _, key := range []string{"json", "xml", "db", "anviling", "other", "anv", "angel", "anvilui", "avl", "anxxil", "anvxy"} {
		if _, err := ParseModelTag(key + `:"name"`); err != nil {
			t.Errorf("unrelated namespace %s: %v", key, err)
		}
	}
}

func TestModelTagValuesNarrowTheEnum(t *testing.T) {
	got, err := ParseModelTag(`anvil:"default=database,values=Draft|Published"`)
	if err != nil || strings.Join(got.Values, ",") != "Draft,Published" || got.StorageTag() != "default=database" {
		t.Fatalf("values: %+v %v", got, err)
	}
}

func TestModelInputTypeCommas(t *testing.T) {
	got, err := ParseModelTag(`anvil:"input=Pair[string,int],member=Value"`)
	if err != nil || got.Input != "Pair[string,int]" || got.Member != "Value" {
		t.Fatalf("generic type: %+v %v", got, err)
	}
	for _, raw := range []string{`anvil:"input=Pair[string,int"`, `anvil:"input=Pair[string,int)"`, `anvil:"input=Pair]"`} {
		if _, err := ParseModelTag(raw); err == nil || !strings.Contains(err.Error(), "unmatched delimiters") {
			t.Fatalf("%s: %v", raw, err)
		}
	}
}
