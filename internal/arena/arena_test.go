package arena_test
import ("testing"; "github.com/LYH2263/go-arena-buf/internal/arena")
func TestResetNoAlias(t *testing.T) {
	a := arena.New(64)
	old := a.Alloc(4)
	copy(old, []byte("abcd"))
	a.Reset()
	newb := a.Alloc(4)
	copy(newb, []byte("wxyz"))
	if string(old) != "abcd" { t.Fatalf("old=%q", old) }
}
