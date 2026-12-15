package render

import (
	"strings"
	"testing"

	"github.com/remoterabbit/open-docs/internal/config"
	"github.com/remoterabbit/open-inspector/pkg/model"
)

func expr(refs ...model.Reference) *model.Expression {
	return &model.Expression{Source: "x", References: refs}
}

func TestCollectCrossReferencesFiltersNonDeclarations(t *testing.T) {
	m := &model.Module{
		Variables: []model.Variable{{Name: "region"}},
		Outputs: []model.Output{{
			Name: "output_name",
			Value: model.Expression{References: []model.Reference{
				{Kind: model.ReferenceVar, Address: "var.region"},
				{Kind: model.ReferenceOther, Address: "each.value"},
			}},
		}},
	}

	got := collectCrossReferences(m)
	if _, ok := got["var.region"]; !ok {
		t.Fatalf("expected a cross-reference to var.region, got %v", got)
	}
	if len(got["var.region"]) != 1 {
		t.Fatalf("expected exactly one referrer of var.region, got %v", got["var.region"])
	}
	ref := got["var.region"][0]
	if ref.From != "output.output_name" {
		t.Errorf("From = %q, want %q", ref.From, "output.output_name")
	}
	if ref.To != "var.region" {
		t.Errorf("To = %q, want %q", ref.To, "var.region")
	}
}

func TestCollectCrossReferencesKeepsOnlyRealTargets(t *testing.T) {
	// var.other is referenced but not declared, so it must be dropped.
	m := &model.Module{
		Variables: []model.Variable{{Name: "region"}},
		Locals: []model.Local{{
			Name: "local_name",
			Value: model.Expression{References: []model.Reference{
				{Kind: model.ReferenceVar, Address: "var.region"},
				{Kind: model.ReferenceVar, Address: "var.other"},
			}},
		}},
	}

	got := collectCrossReferences(m)
	if _, ok := got["var.other"]; ok {
		t.Fatalf("var.other is not a declaration and should be excluded, got %v", got)
	}
	if len(got["var.region"]) != 1 {
		t.Fatalf("expected one referrer of var.region, got %v", got["var.region"])
	}
}

func TestCollectCrossReferencesWalksNestedBodies(t *testing.T) {
	m := &model.Module{
		Variables: []model.Variable{{Name: "cidr"}},
		ManagedResources: []model.Resource{{
			Type: "aws_instance",
			Name: "app",
			NestedBody: &model.Body{
				Attributes: map[string]model.Expression{
					"subnet_id": {References: []model.Reference{{Kind: model.ReferenceVar, Address: "var.subnet"}}},
				},
				Blocks: []model.NestedBlock{{
					Body: model.Body{
						Attributes: map[string]model.Expression{
							"cidr": {References: []model.Reference{{Kind: model.ReferenceVar, Address: "var.cidr"}}},
						},
					},
				}},
			},
		}},
	}

	got := collectCrossReferences(m)
	if len(got["var.cidr"]) != 1 || got["var.cidr"][0].From != "aws_instance.app" {
		t.Fatalf("nested-body reference not captured: %v", got["var.cidr"])
	}
}

func TestCollectCrossReferencesModuleInputsAndExpressions(t *testing.T) {
	m := &model.Module{
		Variables: []model.Variable{{Name: "vpc"}},
		ModuleCalls: []model.ModuleCall{{
			Name:             "child",
			SourceExpression: expr(model.Reference{Kind: model.ReferenceVar, Address: "var.vpc"}),
			Inputs: map[string]model.Expression{
				"cidr": {References: []model.Reference{{Kind: model.ReferenceVar, Address: "var.vpc"}}},
			},
		}},
	}

	got := collectCrossReferences(m)
	if len(got["var.vpc"]) != 2 {
		t.Fatalf("expected 2 referrers of var.vpc (source + input), got %d: %v",
			len(got["var.vpc"]), got["var.vpc"])
	}
}

func TestRenderCrossReferencesDisabled(t *testing.T) {
	var b strings.Builder
	renderCrossReferences(&b, &config.CrossReferencesConfig{Render: false}, &model.Module{}, nil)
	if b.Len() != 0 {
		t.Fatalf("disabled cross-references should produce no output, got %q", b.String())
	}
}

func TestRenderCrossReferencesEmptiesModule(t *testing.T) {
	var b strings.Builder
	renderCrossReferences(&b, config.Default().CrossReferences, &model.Module{}, nil)
	if b.Len() != 0 {
		t.Fatalf("empty module should produce no output, got %q", b.String())
	}
}

func TestRenderCrossReferencesTable(t *testing.T) {
	m := &model.Module{
		Variables: []model.Variable{{Name: "region"}},
		Outputs: []model.Output{{
			Name:  "output_name",
			Value: model.Expression{References: []model.Reference{{Kind: model.ReferenceVar, Address: "var.region"}}},
		}},
	}

	var b strings.Builder
	renderCrossReferences(&b, &config.CrossReferencesConfig{Render: true}, m, func(model.Position) string { return "" })

	got := b.String()
	if !strings.Contains(got, "## Cross-References") {
		t.Fatalf("missing section header, got:\n%s", got)
	}
	if !strings.Contains(got, "| Referenced | Referenced By |") {
		t.Fatalf("missing table header, got:\n%s", got)
	}
	if !strings.Contains(got, "| `var.region` | `output.output_name` |") {
		t.Fatalf("missing expected row, got:\n%s", got)
	}
}
