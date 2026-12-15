package render

import (
	"testing"

	"github.com/remoterabbit/open-inspector/pkg/model"
)

func TestTypeSpecString(t *testing.T) {
	str := &model.TypeSpec{Kind: model.TypeString}
	num := &model.TypeSpec{Kind: model.TypeNumber}
	cases := map[string]struct {
		in   *model.TypeSpec
		want string
	}{
		"primitive": {str, "string"},
		"nested collections": {
			&model.TypeSpec{Kind: model.TypeList, Element: &model.TypeSpec{Kind: model.TypeMap, Element: num}},
			"list(map(number))",
		},
		"object sorts attributes and renders optional defaults": {
			&model.TypeSpec{Kind: model.TypeObject, Attributes: map[string]*model.ObjectAttr{
				"zone": {Type: str},
				"size": {
					Type: num, Optional: true,
					Default: &model.Value{Kind: model.ValueNumber, Number: "1"},
				},
				"tags": {Type: &model.TypeSpec{Kind: model.TypeSet, Element: str}, Optional: true},
			}},
			"object({size = optional(number, 1), tags = optional(set(string)), zone = string})",
		},
		"tuple keeps element order": {
			&model.TypeSpec{Kind: model.TypeTuple, Elements: []*model.TypeSpec{str, num}},
			"tuple([string, number])",
		},
		"dynamic is any": {&model.TypeSpec{Kind: model.TypeDynamic}, "any"},
	}
	for name, tc := range cases {
		if got := typeSpecString(tc.in); got != tc.want {
			t.Errorf("%s: typeSpecString = %q, want %q", name, got, tc.want)
		}
	}
}

func TestValueString(t *testing.T) {
	s := func(v string) *model.Value { return &model.Value{Kind: model.ValueString, String: v} }
	cases := map[string]struct {
		in   *model.Value
		want string
	}{
		"string is quoted and escaped": {s(`say "hi"`), `"say \"hi\""`},
		"empty string stays visible":   {s(""), `""`},
		"false is not omitted":         {&model.Value{Kind: model.ValueBool}, "false"},
		"null":                         {&model.Value{Kind: model.ValueNull}, "null"},
		"list keeps order":             {&model.Value{Kind: model.ValueList, List: []*model.Value{s("b"), s("a")}}, `["b", "a"]`},
		"map sorts keys and nests": {
			&model.Value{Kind: model.ValueMap, Map: map[string]*model.Value{
				"z": s("last"),
				"a": {Kind: model.ValueObject, Object: map[string]*model.Value{
					"n": {Kind: model.ValueNumber, Number: "-1.5"},
				}},
			}},
			`{a = {n = -1.5}, z = "last"}`,
		},
	}
	for name, tc := range cases {
		if got := valueString(tc.in); got != tc.want {
			t.Errorf("%s: valueString = %q, want %q", name, got, tc.want)
		}
	}
}

func TestOneLine(t *testing.T) {
	cases := map[string]string{
		"a | b\n  c": `a \| b c`,
		"  \n\t ":    "-",
		"x ||\ty":    `x \|\| y`,
	}
	for in, want := range cases {
		if got := oneLine(in); got != want {
			t.Errorf("oneLine(%q) = %q, want %q", in, got, want)
		}
	}
}
