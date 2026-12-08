package detail

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nbyoung/tablotui/internal/view/list"
)

// fieldLegend holds four gates: undefined with a risk alone, defined with all
// three fields, design with ten conditions and implementation with none.
func fieldLegend() list.Legend {
	ten := make([]string, 10)
	for i := range ten {
		ten[i] = fmt.Sprintf("condition %d", i+1)
	}
	return list.Legend{Gates: []list.Gate{
		{Key: "undefined", Symbol: "U", Name: "Undefined", Criteria: "Nothing stands", Risk: "Nothing is wanted"},
		{Key: "defined", Symbol: "D", Name: "Defined", Criteria: "A task stands", Risk: "The task is vague",
			Conditions: []string{"It names its outcome", "It names its owner"}, Guidance: []string{"Keep it short"}},
		{Key: "design", Symbol: "P", Name: "Design", Criteria: "A model exists", Risk: "It does not hold",
			Conditions: ten, Guidance: []string{"Sufficient means derivable", "Cite the texts"}},
		{Key: "implementation", Symbol: "I", Name: "Implementation", Criteria: "Artifacts exist"},
	}}
}

// T2 of 04c3: which gate an item shows, and the lines that follow.
func TestGateFieldsByKind(t *testing.T) {
	w := words{legend: fieldLegend()}
	item := func(kind, gate string) list.QueueItem {
		return list.QueueItem{Kind: kind, Gate: gate, Task: list.TaskRef{ID: "e9c6"}}
	}
	t.Run("review, ready and waiting take the item's gate", func(t *testing.T) {
		for _, kind := range []string{"review", "ready", "waiting"} {
			g, ok := w.fieldsGate(item(kind, "design"))
			if !ok || g.Key != "design" {
				t.Errorf("%s: %+v %v", kind, g, ok)
			}
		}
	})
	t.Run("an authorisation takes the definition gate", func(t *testing.T) {
		for _, gate := range []string{"undefined", "design", "defined"} {
			g, ok := w.fieldsGate(item("authorisation", gate))
			if !ok || g.Key != "defined" {
				t.Errorf("authorisation at %s: %+v %v", gate, g, ok)
			}
		}
		lines := texts(w.gateFields(item("authorisation", "undefined"), 3))
		if len(lines) == 0 || lines[0] != "Authorises: D defined, Defined: A task stands" {
			t.Errorf("at undefined: %q", lines)
		}
		if lines := texts(w.gateFields(item("authorisation", "defined"), 3)); len(lines) == 0 || strings.HasPrefix(lines[0], "Authorises") {
			t.Errorf("at defined: %q", lines)
		}
	})
	t.Run("nothing to draw", func(t *testing.T) {
		for _, it := range []list.QueueItem{
			item("reaffirmation", "design"), item("surprise", "design"),
			item("ready", "implementation"), item("ready", "absent"), item("ready", ""),
		} {
			if g, ok := w.fieldsGate(it); ok || len(w.gateFields(it, 0)) != 0 {
				t.Errorf("%s at %q: %+v", it.Kind, it.Gate, g)
			}
		}
		one := words{legend: list.Legend{Gates: fieldLegend().Gates[:1]}}
		if _, ok := one.fieldsGate(item("authorisation", "undefined")); ok {
			t.Error("a legend of one gate draws fields")
		}
	})
	t.Run("lines", func(t *testing.T) {
		lines := w.gateFields(item("ready", "design"), 7)
		var got []string
		for _, l := range lines {
			if l.Item != 7 || l.Task != "e9c6" || l.Gate != "design" {
				t.Errorf("line %q belongs to %d %s %s", l.Text, l.Item, l.Task, l.Gate)
			}
			got = append(got, l.Label+"|"+l.Text)
		}
		want := []string{"|Risk: It does not hold", "|Conditions:"}
		for i := 1; i <= 10; i++ {
			want = append(want, fmt.Sprintf("%d.|condition %d", i, i))
		}
		want = append(want, "|Guidance:", "-|Sufficient means derivable", "-|Cite the texts")
		if !slices.Equal(got, want) {
			t.Errorf("lines\n%q\nwant\n%q", got, want)
		}
		for _, l := range lines {
			if strings.HasSuffix(l.Label, ".") && (l.Hang != 4 || l.Indent != 6) {
				t.Errorf("%s hangs %d at %d, want 4 at 6", l.Label, l.Hang, l.Indent)
			}
		}
		// Up to nine conditions pad to three cells.
		d := w.gateFields(item("ready", "defined"), 0)
		if d[2].Label != "1." || d[2].Hang != 3 {
			t.Errorf("defined: %+v", d[2])
		}
	})
}
