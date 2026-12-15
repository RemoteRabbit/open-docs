package render

import (
	"sort"
	"strings"

	"github.com/remoterabbit/open-docs/internal/config"
	"github.com/remoterabbit/open-inspector/pkg/model"
)

// crossRef records that one declaration references another. From is the
// referencing declaration's address (shown as "Referenced By"); To is the
// referenced declaration's address (shown as "Referenced").
type crossRef struct {
	From string // referencing address, e.g. "var.vpc_cidr"
	To   string // referenced address, e.g. "var.region"
}

// collectCrossReferences walks the module and, for every declaration it holds,
// collects the references that declaration makes to other declarations in the
// same module. It only keeps references whose target is a real declaration in
// the module (var.*, local.*, resource, data, ephemeral, module.*), so the
// resulting map is self-contained and safe to render without a graph.
//
// It reads references from the same places the per-section tables already do:
// the Expression.References on defaults, local values, output values, module
// call expressions and inputs, and the nested bodies of resources. No
// inspector opt-in is required because those references are captured by
// default.
func collectCrossReferences(m *model.Module) map[string][]crossRef {
	decls := declarations(m)
	if len(decls) == 0 {
		return nil
	}

	refs := map[string][]crossRef{}
	add := func(from string, exprs ...*model.Expression) {
		for _, e := range exprs {
			if e == nil {
				continue
			}
			r := crossRef{From: from}
			addRefs(&r, e.References, decls)
			if r.To != "" {
				refs[r.To] = append(refs[r.To], r)
			}
		}
	}

	for _, v := range m.Variables {
		add(varAddr(v.Name), v.Default)
	}
	for _, l := range m.Locals {
		add(localAddr(l.Name), &l.Value)
	}
	for _, o := range m.Outputs {
		add(outputAddr(o.Name), &o.Value)
	}
	for _, c := range m.ModuleCalls {
		add(moduleAddr(c.Name), c.SourceExpression, c.VersionExpression)
		for _, expr := range c.Inputs {
			add(moduleAddr(c.Name), &expr)
		}
	}
	for _, r := range append(append([]model.Resource{}, m.ManagedResources...), m.DataResources...) {
		add(resourceAddr(r.Type, r.Name), exprsFromBody(r.NestedBody)...)
	}
	for _, r := range m.EphemeralResources {
		add(resourceAddr(r.Type, r.Name), exprsFromBody(r.NestedBody)...)
	}

	return refs
}

// addRefs records a reference when it points at a declaration in decls.
func addRefs(r *crossRef, refs []model.Reference, decls map[string]model.DependencyNodeKind) {
	for _, ref := range refs {
		if ref.Kind == model.ReferenceOther {
			continue
		}
		addr := ref.Address
		if ref.Attribute != "" {
			addr += "." + ref.Attribute
		}
		if _, ok := decls[addr]; ok {
			r.To = addr
		}
	}
}

// exprsFromBody walks a resource's nested body and returns every attribute
// expression (recursing into nested blocks) so references inside them are
// captured too.
func exprsFromBody(body *model.Body) []*model.Expression {
	if body == nil {
		return nil
	}
	exprs := make([]*model.Expression, 0, len(body.Attributes))
	for _, expr := range body.Attributes {
		exprs = append(exprs, &expr)
	}
	for _, nb := range body.Blocks {
		exprs = append(exprs, exprsFromBody(&nb.Body)...)
	}
	return exprs
}

// declarations returns a map of every declaration address in the module to its
// dependency-graph kind, used to decide which references to keep.
func declarations(m *model.Module) map[string]model.DependencyNodeKind {
	d := make(map[string]model.DependencyNodeKind)
	for _, v := range m.Variables {
		d[varAddr(v.Name)] = model.DependencyNodeVariable
	}
	for _, l := range m.Locals {
		d[localAddr(l.Name)] = model.DependencyNodeLocal
	}
	for _, o := range m.Outputs {
		d[outputAddr(o.Name)] = model.DependencyNodeOutput
	}
	for _, c := range m.ModuleCalls {
		d[moduleAddr(c.Name)] = model.DependencyNodeModule
	}
	for _, r := range m.ManagedResources {
		d[resourceAddr(r.Type, r.Name)] = model.DependencyNodeResource
	}
	for _, r := range m.DataResources {
		d[resourceAddr(r.Type, r.Name)] = model.DependencyNodeData
	}
	for _, r := range m.EphemeralResources {
		d[resourceAddr(r.Type, r.Name)] = model.DependencyNodeEphemeral
	}
	return d
}

// varAddr, localAddr, etc. build the canonical addresses the model uses.
func varAddr(name string) string           { return "var." + name }
func localAddr(name string) string         { return "local." + name }
func outputAddr(name string) string        { return "output." + name }
func moduleAddr(name string) string        { return "module." + name }
func resourceAddr(typ, name string) string { return typ + "." + name }

// sortRefs orders a set of cross-references by referencing declaration for
// stable, diff-friendly output.
func sortRefs(cs []crossRef) {
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].From != cs[j].From {
			return cs[i].From < cs[j].From
		}
		return cs[i].To < cs[j].To
	})
}

// renderCrossReferences renders the "used by" table: for every declaration that
// other declarations reference, a row lists the referencing declaration.
// Declarations that nothing references are omitted.
func renderCrossReferences(
	b *strings.Builder,
	cfg *config.CrossReferencesConfig,
	m *model.Module,
	pos func(model.Position) string,
) {
	if !cfg.Render {
		return
	}

	refs := collectCrossReferences(m)
	if len(refs) == 0 {
		return
	}

	rows := make([]crossRef, 0, len(refs))
	for _, rs := range refs {
		sortRefs(rs)
		rows = append(rows, rs...)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].To < rows[j].To })

	b.WriteString("## Cross-References\n\n")
	writeTable(b, []column[crossRef]{
		col("Referenced", cfg.Render, func(p crossRef) string {
			return code(p.To)
		}),
		col("Referenced By", cfg.Render, func(p crossRef) string {
			return code(p.From)
		}),
	}, rows)
}
