package program

import "testing"

func TestVisibilityIsNotInherited(t *testing.T) {
	resolved, _ := ResolveInheritance([]Program{
		{Name: "base", Visibility: Private},
		{Name: "app", Inherit: "base"},
		{Name: "derived-base", Inherit: "base", Visibility: Private},
	})

	want := map[string]Visibility{"base": Private, "app": Public, "derived-base": Private}
	for _, prog := range resolved {
		if prog.Visibility != want[prog.Name] {
			t.Errorf("visibility of %s = %d, want %d", prog.Name, prog.Visibility, want[prog.Name])
		}
	}
}
