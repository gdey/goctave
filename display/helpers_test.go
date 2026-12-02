package display

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/gdey/goctave/value"
)

var (
	inf = math.Inf(1)
	nan = math.NaN()
)

func row(xs ...float64) *value.Array { return value.Row(xs...) }
func col(xs ...float64) *value.Array { return value.Col(xs...) }
func num(x float64) *value.Array     { return value.Scalar(x) }
func str(s string) *value.Array      { return value.Str(s) }

// mat builds an r x c matrix from row-major values (as written in Octave).
func mat(r, c int, xs ...float64) *value.Array {
	cm := make([]float64, len(xs))
	for i := 0; i < r; i++ {
		for j := 0; j < c; j++ {
			cm[i+j*r] = xs[i*c+j]
		}
	}
	return value.Matrix(r, c, cm)
}

func seq(lo, hi int) *value.Array {
	xs := make([]float64, 0, hi-lo+1)
	for i := lo; i <= hi; i++ {
		xs = append(xs, float64(i))
	}
	return value.Row(xs...)
}

func crow(zs ...complex128) *value.Array {
	return value.ComplexMatrix([]int{1, len(zs)}, zs)
}

func typed[T value.Elem](r, c int, xs ...T) *value.Array {
	return value.New([]int{r, c}, xs)
}

// rangeOf returns the elements of base:inc:limit as an ordinary matrix.
func rangeOf(base, inc, limit float64) *value.Array {
	return vrange(base, inc, limit).DropRange()
}

// vrange returns base:inc:limit carrying the range mark.
func vrange(base, inc, limit float64) *value.Array {
	r, err := value.Range(base, inc, limit)
	if err != nil {
		panic(err)
	}
	return r
}

func ccol(zs ...complex128) *value.Array {
	return value.ComplexMatrix([]int{len(zs), 1}, zs)
}

func single(r, c int, xs ...float32) *value.Array { return typed(r, c, xs...) }

func cell(vs ...value.Value) *value.Cell { return value.CellRow(vs...) }

func strct(kv ...any) *value.Struct {
	s := value.NewStruct()
	for i := 0; i+1 < len(kv); i += 2 {
		s.Set(kv[i].(string), kv[i+1].(value.Value))
	}
	return s
}

// oracleCase is one case of testdata/oracle_cases.m: Octave statements and
// the output this package expects them to print.
type oracleCase struct {
	id         string
	code       string // statements to run
	want       string // exact expected output of code
	unverified bool   // the table marks the expectation as a guess
	probe      bool   // want is the package output, not a hand-written string
}

var oracle []oracleCase

func addOracle(id, code, want string, unverified bool) {
	oracle = append(oracle, oracleCase{id: id, code: code, want: want, unverified: unverified})
}

// addProbe registers a case whose expectation is whatever the package
// prints today (see probes_test.go).
func addProbe(id, code, got string) {
	oracle = append(oracle, oracleCase{id: id, code: code, want: got, unverified: true, probe: true})
}

// ranTables records which table tests have run (and registered their oracle
// cases) in this process.
var ranTables = map[string]bool{}

// oracleTables is the number of tables that register oracle cases.
const oracleTables = 8

// truthRuns lists the ground truth available: each entry pairs an oracle
// script with the output a real GNU Octave printed for it. To add a run,
// copy the script that was executed next to its output and append the pair
// (later runs win over earlier ones). Cases are matched by their code, not
// by their id, so the tables may be reordered and extended freely.
var truthRuns = []struct {
	script, actual string
	// endsWithBlank marks a capture that ends with one extra newline
	// after the output of the last case.
	endsWithBlank bool
}{
	// Octave 11.3.0; the run aborted in case T009, so it covers the first
	// 334 cases of the first generation of the script.
	{script: "testdata/oracle_cases_v1.m", actual: "testdata/oracle_actual_octave11.3.txt"},
	// Octave 11.3.0; the complete second generation of the script (939
	// cases, each wrapped in try/catch).
	{script: "testdata/oracle_cases_v2.m", actual: "testdata/oracle_actual_v2_octave11.3.txt", endsWithBlank: true},
}

const caseHeader = "--- case "

// parseOracleScript returns the code of every case of an oracle script,
// keyed by case id. It understands both the plain first-generation layout
// and the try/catch layout written by checkOracleFiles.
func parseOracleScript(src string) map[string]string {
	codes := map[string]string{}
	lines := strings.Split(src, "\n")
	id := ""
	var body []string
	flush := func() {
		if id == "" {
			return
		}
		if len(body) > 0 && body[0] == "try" {
			for i, l := range body {
				if l == "catch err" {
					body = body[1:i]
					break
				}
			}
		}
		codes[id] = strings.TrimRight(strings.Join(body, "\n"), "\n")
	}
	for _, l := range lines {
		if rest, ok := strings.CutPrefix(l, "disp('"+caseHeader); ok {
			flush()
			id, _, _ = strings.Cut(strings.TrimSuffix(rest, "')"), " ")
			body = nil
			continue
		}
		if id != "" {
			body = append(body, l)
		}
	}
	flush()
	return codes
}

// parseOracleOutput splits the output of an oracle script into the text
// printed by each case, keyed by case id.
func parseOracleOutput(out string) map[string]string {
	res := map[string]string{}
	id := ""
	for _, l := range strings.SplitAfter(out, "\n") {
		if rest, ok := strings.CutPrefix(l, caseHeader); ok {
			id, _, _ = strings.Cut(strings.TrimSuffix(rest, "\n"), " ")
			res[id] = ""
			continue
		}
		if id != "" {
			res[id] += l
		}
	}
	return res
}

// loadTruth returns what a real Octave printed, keyed by case code.
func loadTruth(t *testing.T) map[string]string {
	t.Helper()
	truth := map[string]string{}
	for _, run := range truthRuns {
		script, err := os.ReadFile(run.script)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := os.ReadFile(run.actual)
		if err != nil {
			t.Fatal(err)
		}
		codes := parseOracleScript(string(script))
		text := string(actual)
		if run.endsWithBlank {
			text = strings.TrimSuffix(text, "\n")
		}
		for id, out := range parseOracleOutput(text) {
			code, ok := codes[id]
			if !ok {
				t.Fatalf("%s: case %s is not in %s", run.actual, id, run.script)
			}
			if strings.HasPrefix(out, "error: ") {
				// An uncaught error ended that run; the case is covered by
				// an explicit test instead (see TestMat2Str).
				continue
			}
			truth[code] = out
		}
	}
	return truth
}

// checkOracleTruth compares every registered case that has ground truth
// with what the real Octave printed, and checks that no verified case was
// dropped from the tables or is still tagged as a guess.
func checkOracleTruth(t *testing.T) {
	truth := loadTruth(t)
	seen := map[string]bool{}
	matched := 0
	for _, c := range oracle {
		out, ok := truth[c.code]
		if !ok {
			continue
		}
		seen[c.code] = true
		if out != c.want {
			t.Errorf("%s: %s\n package: %q\n  octave: %q", c.id, c.code, c.want, out)
			continue
		}
		matched++
		if c.unverified && !c.probe {
			t.Errorf("%s: %s is verified by the ground truth; drop its UNVERIFIED tag", c.id, c.code)
		}
	}
	for code := range truth {
		if !seen[code] {
			t.Errorf("verified case is no longer in the tables: %s", code)
		}
	}
	// Two cases may share their code, so the truth has fewer entries than
	// there are cases.
	t.Logf("ground truth: %d cases match (%d distinct verified statements)", matched, len(truth))
}

// checkOracleFiles checks that testdata/oracle_cases.m (a script to run in
// real Octave) and testdata/oracle_expected.txt (what this package expects
// it to print) are in sync with the test tables. Set GOCTAVE_WRITE_ORACLE=1
// to regenerate them.
//
// Every case is wrapped in try/catch so that an error in one case (printed
// as "ERROR: message") cannot end the run. Cases without ground truth are
// tagged UNVERIFIED in their header.
func checkOracleFiles(t *testing.T) {
	truth := loadTruth(t)
	var script, expect strings.Builder
	script.WriteString("% Oracle script for package display: run with a real GNU Octave,\n")
	script.WriteString("%   octave --no-gui --norc --quiet oracle_cases.m > actual.txt\n")
	script.WriteString("% and diff actual.txt against oracle_expected.txt.\n")
	script.WriteString("% Cases marked UNVERIFIED have not been compared with a real Octave yet.\n")
	script.WriteString("% Generated from the test tables (GOCTAVE_WRITE_ORACLE=1 go test ./display/).\n")
	script.WriteString("1;\nformat short\n")
	ids := map[string]bool{}
	for _, c := range oracle {
		if ids[c.id] {
			t.Errorf("duplicate oracle case id %s", c.id)
		}
		ids[c.id] = true
		head := caseHeader + c.id
		if _, ok := truth[c.code]; !ok {
			head += " UNVERIFIED"
		}
		script.WriteString("disp('" + head + "')\ntry\n" + c.code + "\ncatch err\ndisp(['ERROR: ' err.message])\nend\n")
		if strings.Contains(c.code, "format ") {
			script.WriteString("format short\n")
		}
		expect.WriteString(head + "\n" + c.want)
	}
	files := map[string]string{
		"testdata/oracle_cases.m":      script.String(),
		"testdata/oracle_expected.txt": expect.String(),
	}
	for name, content := range files {
		if os.Getenv("GOCTAVE_WRITE_ORACLE") != "" {
			if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%v (run with GOCTAVE_WRITE_ORACLE=1 to create it)", err)
		}
		if string(got) != content {
			t.Errorf("%s is out of date; regenerate with GOCTAVE_WRITE_ORACLE=1", name)
		}
	}
}
