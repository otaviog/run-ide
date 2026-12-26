package catch2

import "testing"

func TestTestSpec(t *testing.T) {
	got := TestSpec([]string{"plain", `a, [b] "c" \d`, "-dash", "~tilde", "mid-dash"})
	want := `plain,a\, \[b] \"c\" \\d,\-dash,\~tilde,mid-dash`
	if got != want {
		t.Errorf("TestSpec() = %s, want %s", got, want)
	}
}
