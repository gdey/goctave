package stdlib

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gdey/goctave/ast"
)

func mapFS(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for name, src := range files {
		m[name] = &fstest.MapFile{Data: []byte(src)}
	}
	return m
}

var tree = map[string]string{
	"lib/twice.m":            "function y = twice(x)\n  y = helper(x) + helper(x);\nend\n",
	"lib/private/helper.m":   "function y = helper(x)\n  y = deeper(x);\nend\n",
	"lib/private/deeper.m":   "function y = deeper(x)\n  y = x;\nend\n",
	"lib/withsub.m":          "function y = withsub(x)\n  y = sub1(x) * 2;\nend\nfunction y = sub1(x)\n  y = x + 1;\nend\n",
	"lib/script1.m":          "a = 1;\nb = a + 1;\n",
	"lib/broken.m":           "function y = broken(x)\n  y = (x + ;\nend\n",
	"lib/+geo/area.m":        "function a = area(w, h)\n  a = w * h;\nend\n",
	"lib/+geo/+deep/vol.m":   "function v = vol(w)\n  v = w^3;\nend\n",
	"lib/@cls/method.m":      "function method(x)\nend\n",
	"lib/sub/inner.m":        "function y = inner()\n  y = 1;\nend\n",
	"lib/sub/deep/deepest.m": "function y = deepest()\n  y = 2;\nend\n",
	"lib/.hidden/secret.m":   "function secret()\nend\n",
	"other/twice.m":          "function y = twice(x)\n  y = 3 * x;\nend\n",
	"other/helper.m":         "function y = helper(x)\n  y = -x;\nend\n",
	"other/notes.txt":        "not code",
}

func TestResolveBasics(t *testing.T) {
	r := New()
	r.AddFS(mapFS(tree), "lib", "other")

	f, ok := r.ResolveFunction("twice", "")
	if !ok || f == nil {
		t.Fatal("twice not found")
	}
	if f.Name != "lib/twice.m" {
		t.Errorf("file name = %q, want lib/twice.m", f.Name)
	}
	if len(f.Functions) != 1 || f.Functions[0].Name != "twice" {
		t.Errorf("unexpected functions in %s", f.Name)
	}
	// same pointer on every call (the interpreter caches by identity)
	if f2, _ := r.ResolveFunction("twice", ""); f2 != f {
		t.Error("ResolveFunction returned a different *ast.File for the same file")
	}
	// subfunctions are in the file, not separately callable
	ws, ok := r.ResolveFunction("withsub", "")
	if !ok || len(ws.Functions) != 2 {
		t.Fatalf("withsub: ok=%v", ok)
	}
	if _, ok := r.ResolveFunction("sub1", ""); ok {
		t.Error("subfunction sub1 must not be resolvable by name")
	}
	// scripts
	sc, ok := r.ResolveFunction("script1", "")
	if !ok || len(sc.Functions) != 0 || len(sc.Body) != 2 {
		t.Errorf("script1: ok=%v", ok)
	}
	for _, missing := range []string{"nope", "notes", "method", "secret", "inner", "", "a/b", "private"} {
		if _, ok := r.ResolveFunction(missing, ""); ok {
			t.Errorf("%q should not resolve", missing)
		}
	}
}

func TestPrivate(t *testing.T) {
	r := New()
	r.AddFS(mapFS(tree), "lib", "other")
	// From top level, helper is other/helper.m; deeper is invisible.
	h, ok := r.ResolveFunction("helper", "")
	if !ok || h.Name != "other/helper.m" {
		t.Fatalf("top-level helper = %v, %v", h, ok)
	}
	if _, ok := r.ResolveFunction("deeper", ""); ok {
		t.Error("private function visible from top level")
	}
	// From lib/twice.m the private one wins.
	tw, _ := r.ResolveFunction("twice", "")
	h, ok = r.ResolveFunction("helper", tw.Name)
	if !ok || h.Name != "lib/private/helper.m" {
		t.Fatalf("helper from twice = %v, %v", h, ok)
	}
	// A private function sees its private siblings.
	d, ok := r.ResolveFunction("deeper", h.Name)
	if !ok || d.Name != "lib/private/deeper.m" {
		t.Fatalf("deeper from helper = %v, %v", d, ok)
	}
	// ... and the normal path.
	if w, ok := r.ResolveFunction("withsub", h.Name); !ok || w.Name != "lib/withsub.m" {
		t.Error("path function not visible from a private function")
	}
	// From other/twice.m there is no private dir.
	r2 := New()
	r2.AddFS(mapFS(tree), "other", "lib")
	tw2, _ := r2.ResolveFunction("twice", "")
	if tw2.Name != "other/twice.m" {
		t.Fatalf("path order not honoured: %s", tw2.Name)
	}
	if h, _ := r2.ResolveFunction("helper", tw2.Name); h == nil || h.Name != "other/helper.m" {
		t.Error("helper from other/twice.m should be other/helper.m")
	}
	// An unknown caller is harmless.
	if h, _ := r.ResolveFunction("helper", "no/such/file.m"); h == nil || h.Name != "other/helper.m" {
		t.Error("unknown caller should fall back to the path")
	}
}

func TestPackages(t *testing.T) {
	r := New()
	r.AddFS(mapFS(tree), "lib")
	if f, ok := r.ResolveFunction("geo.area", ""); !ok || f.Name != "lib/+geo/area.m" {
		t.Errorf("geo.area: %v %v", f, ok)
	}
	if f, ok := r.ResolveFunction("geo.deep.vol", ""); !ok || f.Name != "lib/+geo/+deep/vol.m" {
		t.Errorf("geo.deep.vol: %v %v", f, ok)
	}
	for _, n := range []string{"area", "geo.nope", "geo.", ".area", "nopkg.area"} {
		if _, ok := r.ResolveFunction(n, ""); ok {
			t.Errorf("%q should not resolve", n)
		}
	}
	names := r.Names()
	want := []string{"broken", "geo.area", "geo.deep.vol", "script1", "twice", "withsub"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("Names = %v, want %v", names, want)
	}
}

func TestParseErrorStub(t *testing.T) {
	r := New()
	r.AddFS(mapFS(tree), "lib")
	f, ok := r.ResolveFunction("broken", "")
	if !ok || f == nil {
		t.Fatal("broken.m must resolve (to an error-raising stub)")
	}
	if len(f.Functions) != 1 || f.Functions[0].Name != "broken" {
		t.Fatalf("stub should define function broken")
	}
	// The stub's body is a call to error() carrying the file name.
	var text []string
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.String); ok {
			text = append(text, s.Value)
		}
		return true
	})
	joined := strings.Join(text, "|")
	if !strings.Contains(joined, "lib/broken.m") || !strings.Contains(joined, "parse error near line 2") {
		t.Errorf("stub strings = %q", joined)
	}
	if errs := r.ParseErrors("broken"); len(errs) == 0 || errs[0].Span.Start.Line != 2 {
		t.Errorf("ParseErrors = %v", errs)
	}
	if errs := r.ParseErrors("twice"); len(errs) != 0 {
		t.Errorf("twice has parse errors: %v", errs)
	}
}

func TestCacheAndRehash(t *testing.T) {
	fsys := mapFS(map[string]string{"f.m": "function y = f()\n y = 1;\nend\n"})
	r := New()
	r.AddFS(fsys)
	f1, ok := r.ResolveFunction("f", "")
	if !ok {
		t.Fatal("f not found")
	}
	if _, ok := r.ResolveFunction("g", ""); ok {
		t.Fatal("g found too early")
	}
	// Changes are invisible until Rehash (positive and negative caching).
	fsys["f.m"] = &fstest.MapFile{Data: []byte("function y = f()\n y = 2;\nend\nfunction s()\nend\n")}
	fsys["g.m"] = &fstest.MapFile{Data: []byte("x = 1;\n")}
	if f, _ := r.ResolveFunction("f", ""); f != f1 {
		t.Error("cached file was re-parsed without Rehash")
	}
	if _, ok := r.ResolveFunction("g", ""); ok {
		t.Error("negative cache not used")
	}
	r.Rehash()
	f2, _ := r.ResolveFunction("f", "")
	if f2 == f1 || len(f2.Functions) != 2 {
		t.Error("Rehash did not reload f.m")
	}
	if _, ok := r.ResolveFunction("g", ""); !ok {
		t.Error("g not found after Rehash")
	}
	delete(fsys, "f.m")
	r.Rehash()
	if _, ok := r.ResolveFunction("f", ""); ok {
		t.Error("deleted file still resolves after Rehash")
	}
}

func TestPathManagement(t *testing.T) {
	fsys := mapFS(tree)
	r := New()
	r.AddFSRecursive(fsys, "lib")
	want := []string{"lib", "lib/sub", "lib/sub/deep"}
	if got := r.Path(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Path = %v, want %v", got, want)
	}
	if _, ok := r.ResolveFunction("deepest", ""); !ok {
		t.Error("deepest not found on recursive path")
	}
	if !r.Remove("lib/sub/deep") || r.Remove("lib/sub/deep") {
		t.Error("Remove should succeed once")
	}
	if _, ok := r.ResolveFunction("deepest", ""); ok {
		t.Error("deepest still found after Remove")
	}
	if !r.AddKnown("other", true) {
		t.Fatal("AddKnown(other) failed")
	}
	if r.AddKnown("nowhere", true) || r.AddKnown("../etc", true) || r.AddKnown("other/twice.m", true) {
		t.Error("AddKnown accepted a bad directory")
	}
	if got := r.Path(); got[0] != "other" {
		t.Errorf("front insert failed: %v", got)
	}
	if f, _ := r.ResolveFunction("twice", ""); f.Name != "other/twice.m" {
		t.Errorf("twice = %s", f.Name)
	}
	// adding again moves, never duplicates
	r.AddFS(fsys, "other")
	if got := r.Path(); len(got) != 3 || got[2] != "other" {
		t.Errorf("re-add: %v", got)
	}
	if name, ok := r.Which("twice"); !ok || name != "lib/twice.m" {
		t.Errorf("Which = %q, %v", name, ok)
	}
	if sub, ok := r.GenPathKnown("lib/sub"); !ok || !reflect.DeepEqual(sub, []string{"lib/sub", "lib/sub/deep"}) {
		t.Errorf("GenPathKnown = %v", sub)
	}
	if got := GenPath(fsys, "missing"); got != nil {
		t.Errorf("GenPath(missing) = %v", got)
	}
}

func TestCloneSharesCache(t *testing.T) {
	r := New()
	r.AddFS(mapFS(tree), "lib")
	f1, _ := r.ResolveFunction("twice", "")
	c := r.Clone()
	if f2, _ := c.ResolveFunction("twice", ""); f2 != f1 {
		t.Error("clone re-parsed a cached file")
	}
	c.Remove("lib")
	if _, ok := c.ResolveFunction("twice", ""); ok {
		t.Error("clone still resolves after its path was emptied")
	}
	if _, ok := r.ResolveFunction("twice", ""); !ok {
		t.Error("original lost its path when the clone changed")
	}
	// concurrent use
	done := make(chan bool)
	for i := 0; i < 8; i++ {
		go func() {
			cl := r.Clone()
			for j := 0; j < 50; j++ {
				cl.ResolveFunction("withsub", "")
				cl.ResolveFunction("broken", "")
				cl.ResolveFunction("zzz", "lib/twice.m")
			}
			done <- true
		}()
	}
	for i := 0; i < 8; i++ {
		<-done
	}
}

func TestReadFile(t *testing.T) {
	r := New()
	r.AddFS(mapFS(tree), "lib")
	for _, name := range []string{"script1.m", "lib/script1.m", "other/notes.txt"} {
		if _, _, err := r.ReadFile(name); err != nil {
			t.Errorf("ReadFile(%q): %v", name, err)
		}
	}
	for _, name := range []string{"../x", "/etc/passwd", "nope.m", ""} {
		if _, _, err := r.ReadFile(name); err == nil {
			t.Errorf("ReadFile(%q) should fail", name)
		}
	}
}

func TestOSDirs(t *testing.T) {
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "a", "private"), 0o755))
	must(os.MkdirAll(filepath.Join(dir, "a", "b"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "a", "fa.m"), []byte("function fa()\nend\n"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "a", "b", "fb.m"), []byte("function fb()\nend\n"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "a", "private", "fp.m"), []byte("function fp()\nend\n"), 0o644))

	r := New()
	if err := r.AddDir(filepath.Join(dir, "missing"), false); err == nil {
		t.Error("AddDir of a missing directory should fail")
	}
	must(r.AddDirRecursive(filepath.Join(dir, "a")))
	if got := r.Path(); len(got) != 2 {
		t.Fatalf("Path = %v", got)
	}
	fa, ok := r.ResolveFunction("fa", "")
	if !ok {
		t.Fatal("fa not found")
	}
	if want := filepath.ToSlash(filepath.Join(dir, "a", "fa.m")); fa.Name != want {
		t.Errorf("name = %q, want %q", fa.Name, want)
	}
	if _, ok := r.ResolveFunction("fb", ""); !ok {
		t.Error("fb not found")
	}
	if _, ok := r.ResolveFunction("fp", ""); ok {
		t.Error("private fp visible from top level")
	}
	if _, ok := r.ResolveFunction("fp", fa.Name); !ok {
		t.Error("private fp not visible from fa")
	}
	if !r.Remove(filepath.Join(dir, "a", "b")) {
		t.Error("Remove by OS path failed")
	}
	if _, _, err := r.ReadFile(filepath.Join(dir, "a", "fa.m")); err != nil {
		t.Errorf("ReadFile by full name: %v", err)
	}
}

func TestHostAccessSwitch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hostfn.m"), []byte("function r = hostfn()\n r = 1;\nend\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	r := New()
	if !r.HostAccess() {
		t.Fatal("host access must be on by default")
	}
	if err := r.AddDir(dir, false); err != nil {
		t.Fatal(err)
	}
	r.SetHostAccess(false)
	other := t.TempDir()
	if err := r.AddDir(other, false); !errors.Is(err, ErrHostAccess) {
		t.Fatalf("AddDir after SetHostAccess(false): err = %v, want ErrHostAccess", err)
	}
	if err := r.AddDirRecursive(other); !errors.Is(err, ErrHostAccess) {
		t.Fatalf("AddDirRecursive after SetHostAccess(false): err = %v, want ErrHostAccess", err)
	}
	// What was added explicitly stays usable, including its
	// subdirectories by absolute name.
	if _, ok := r.ResolveFunction("hostfn", ""); !ok {
		t.Fatal("function of an explicitly added directory not found")
	}
	if !r.AddKnown(sub, false) {
		t.Fatal("AddKnown of a subdirectory of an added directory failed")
	}
	if r.AddKnown(other, false) {
		t.Fatal("AddKnown reached a directory that was never added")
	}
	if c := r.Clone(); c.HostAccess() {
		t.Fatal("Clone must inherit the host access setting")
	}
	if !r.Remove(sub) {
		t.Fatal("Remove by absolute name failed with host access off")
	}
}

// Generation changes with every change that can alter a lookup.
func TestResolverGeneration(t *testing.T) {
	fsys := fstest.MapFS{"lib/f.m": {Data: []byte("function y = f()\n  y = 1;\nend\n")}}
	r := New()
	g0 := r.Generation()
	r.AddFS(fsys, "lib")
	g1 := r.Generation()
	r.Rehash()
	g2 := r.Generation()
	r.Remove("lib")
	g3 := r.Generation()
	if !(g0 < g1 && g1 < g2 && g2 < g3) {
		t.Fatalf("generations did not increase: %d %d %d %d", g0, g1, g2, g3)
	}
	c := r.Clone()
	gc := c.Generation()
	r.Rehash() // the listing cache is shared, so the clone sees it too
	if c.Generation() == gc {
		t.Errorf("Rehash of the original did not change the clone's generation")
	}
}
