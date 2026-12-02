package value

import (
	"errors"
	"math"
	"sync"
	"testing"
	"time"
)

func TestGoroutineKey(t *testing.T) {
	a := goroutineKey()
	if a == 0 || a != goroutineKey() {
		t.Fatalf("goroutineKey is not stable: %#x", a)
	}
	ch := make(chan uintptr)
	hold := make(chan struct{})
	for i := 0; i < 4; i++ {
		go func() { ch <- goroutineKey(); <-hold }()
	}
	seen := map[uintptr]bool{a: true}
	for i := 0; i < 4; i++ {
		k := <-ch
		if seen[k] {
			t.Errorf("goroutine key %#x is not unique among live goroutines", k)
		}
		seen[k] = true
	}
	close(hold)
}

func TestNumelSaturates(t *testing.T) {
	cases := []struct {
		dims []int
		want int
	}{
		{[]int{2, 3}, 6},
		{[]int{3037000500, 3037000500}, math.MaxInt},
		{[]int{3037000500, 3037000500, 0}, 0},
		{[]int{0, 1 << 40}, 0},
		{[]int{1 << 32, 1 << 32}, math.MaxInt},
	}
	for _, c := range cases {
		if got := numelOf(c.dims); got != c.want {
			t.Errorf("numelOf(%v) = %d, want %d", c.dims, got, c.want)
		}
	}
}

func isOOM(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.ID == "Octave:out-of-memory"
}

func TestCheckAlloc(t *testing.T) {
	if err := CheckAlloc(10, 8); err != nil {
		t.Errorf("small request rejected: %v", err)
	}
	for _, c := range []struct {
		n  int64
		es int
	}{{-1, 8}, {math.MaxInt64, 8}, {1 << 40, 8}, {1 << 62, 16}} {
		if err := CheckAlloc(c.n, c.es); !isOOM(err) {
			t.Errorf("CheckAlloc(%d, %d) = %v, want out of memory", c.n, c.es, err)
		}
	}
	if _, err := CheckDims([]int{1 << 32, 1 << 32}, 8); !isOOM(err) {
		t.Errorf("CheckDims overflow = %v", err)
	}
	if n, err := CheckDims([]int{1 << 40, 0}, 8); err != nil || n != 0 {
		t.Errorf("CheckDims empty = %d, %v", n, err)
	}
}

// TestHugeRequestsDoNotPanicGo runs requests that used to die with
// "makeslice: len out of range" or a fatal out-of-memory condition.
func TestHugeRequestsDoNotPanicGo(t *testing.T) {
	huge := Zeros(Double, 1<<40, 0)
	wide := Zeros(Double, 0, 1<<40)
	cases := []struct {
		name string
		f    func() error
	}{
		{"zeros", func() (err error) { defer RecoverAlloc(&err); Zeros(Double, 100000, 100000); return nil }},
		{"cell", func() (err error) { defer RecoverAlloc(&err); NewCell(1e9, 1e9); return nil }},
		{"outer product of empties", func() error { _, err := Binary(OpMul, huge, wide); return err }},
		{"index growth", func() error {
			_, err := IndexAssign(Empty(), []Idx{IdxInt(1e12)}, Scalar(1))
			return err
		}},
		{"char growth", func() error { _, err := IndexAssign(Str("a"), []Idx{IdxInt(1e11)}, Str("b")); return err }},
		{"broadcast", func() error {
			a, _ := Range(1, 1, 1e5)
			b, _ := Unary(OpTranspose, a)
			_, err := Binary(OpEq, b, a)
			return err
		}},
		{"range", func() error { _, err := Range(1, 1, 1e12); return err }},
		{"reshape overflow", func() error { _, err := Resize(Scalar(1), 3037000500, 3037000500); return err }},
		{"struct array", func() error {
			_, err := SetFieldIndexed(nil, []Idx{IdxInt(1e10)}, "a", Scalar(1))
			return err
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start := time.Now()
			err := c.f()
			if err == nil {
				t.Fatalf("no error")
			}
			if !isOOM(err) {
				// Some operations have their own, earlier error; what
				// matters is that there is one and no Go panic.
				t.Logf("error is not out-of-memory: %v", err)
			}
			if d := time.Since(start); d > 2*time.Second {
				t.Errorf("took %v", d)
			}
		})
	}
}

func TestBudgetCharges(t *testing.T) {
	var b Budget
	b.Limit = 1 << 20
	live := int64(0)
	recounts := 0
	b.Recount = func() int64 { recounts++; return live }
	b.Enter()
	defer b.Leave()

	// Garbage is forgiven by the recount once the scope's in-flight bytes
	// are dropped.
	for i := 0; i < 100; i++ {
		_ = Zeros(Double, 1, 10000) // 80 kB
		b.SetTemp(0)
	}
	if recounts == 0 {
		t.Errorf("no recount although 8 MB were charged against 1 MB")
	}
	// Live memory is not.
	live = 900 << 10
	var err error
	func() {
		defer RecoverAlloc(&err)
		_ = Zeros(Double, 1, 50000) // 400 kB
	}()
	if !isOOM(err) {
		t.Errorf("allocation above the live budget: %v", err)
	}
	// In-flight memory counts too.
	live = 0
	b.SetTemp(0)
	err = nil
	func() {
		defer RecoverAlloc(&err)
		for i := 0; i < 100; i++ {
			_ = Zeros(Double, 1, 10000)
		}
	}()
	if !isOOM(err) {
		t.Errorf("in-flight allocations above the budget: %v", err)
	}
	// An error-returning operation reports it as an error.
	b.SetTemp(0)
	big := Zeros(Double, 1, 100000) // 800 kB, fits
	b.SetTemp(0)
	live = 800 << 10
	if _, err := Binary(OpAdd, big, big); !isOOM(err) {
		t.Errorf("Binary above budget: %v", err)
	}
}

// TestBudgetPerGoroutine checks that concurrent evaluations are charged
// separately.
func TestBudgetPerGoroutine(t *testing.T) {
	var wg sync.WaitGroup
	totals := make([]int64, 8)
	for g := range totals {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var b Budget
			b.Enter()
			defer b.Leave()
			for i := 0; i < 200; i++ {
				_ = Zeros(Double, 1, 100*(g+1))
			}
			totals[g] = b.Total()
		}()
	}
	wg.Wait()
	for g, got := range totals {
		want := int64(200) * (int64(800*(g+1)) + allocOverhead)
		if got != want {
			t.Errorf("goroutine %d was charged %d bytes, want %d", g, got, want)
		}
	}
	// Nothing is charged to a goroutine without a budget.
	if b := currentBudget(); b != nil {
		t.Errorf("budget leaked to the test goroutine")
	}
}

func TestEqualSharedAndDeep(t *testing.T) {
	// A DAG with 2^200 paths.
	var x Value = Scalar(1)
	for i := 0; i < 200; i++ {
		Share(x)
		x = CellFrom([]int{1, 2}, []Value{x, x})
	}
	var y Value = Scalar(1)
	for i := 0; i < 200; i++ {
		Share(y)
		y = CellFrom([]int{1, 2}, []Value{y, y})
	}
	done := make(chan bool, 2)
	go func() { done <- Equal(x, x); done <- Equal(x, y) }()
	for i := 0; i < 2; i++ {
		select {
		case eq := <-done:
			if !eq {
				t.Errorf("equal DAGs compare unequal")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("Equal on a shared value does exponential work")
		}
	}
	// One million levels deep: no stack overflow.
	var d Value = Scalar(1)
	for i := 0; i < 1000000; i++ {
		d = CellFrom([]int{1, 1}, []Value{d})
	}
	if !Equal(d, d) {
		t.Errorf("deep cell not equal to itself")
	}
	// NaN keeps a value from being equal to itself, also when shared.
	n := Share(CellFrom([]int{1, 1}, []Value{Scalar(math.NaN())}))
	if Equal(n, n) {
		t.Errorf("isequal({NaN}, {NaN}) must be false")
	}
	// A map that contains itself.
	m, _ := NewMap("char", "any")
	_ = m.Set(Str("self"), m)
	m2, _ := NewMap("char", "any")
	_ = m2.Set(Str("self"), m2)
	if !Equal(m, m) {
		t.Errorf("map not equal to itself")
	}
	_ = Equal(m, m2) // must terminate
}

func TestSizer(t *testing.T) {
	a := Zeros(Double, 1, 1000)
	if got := SizeOf(a, 0); got != 8000+allocOverhead {
		t.Errorf("SizeOf(array) = %d", got)
	}
	Share(a)
	c := CellFrom([]int{1, 3}, []Value{a, a, a})
	want := int64(allocOverhead + 3*16 + 8000 + allocOverhead)
	if got := SizeOf(c, 0); got != want {
		t.Errorf("SizeOf(cell sharing one array) = %d, want %d", got, want)
	}
	var x Value = Scalar(1)
	for i := 0; i < 100; i++ {
		Share(x)
		x = CellFrom([]int{1, 2}, []Value{x, x})
	}
	if got := SizeOf(x, 0); got > 100*(allocOverhead+32)+2*allocOverhead {
		t.Errorf("SizeOf(DAG) = %d: shared parts counted more than once", got)
	}
	if got := SizeOf(x, 10); got != math.MaxInt64 {
		t.Errorf("SizeOf with node cap = %d, want MaxInt64", got)
	}
}
