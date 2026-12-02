package goctave

import (
	"fmt"
	"strings"
	"testing"
)

func TestMarkdownTable(t *testing.T) {
	in := New()
	eval := func(expr string) Value {
		t.Helper()
		mustEval(t, in, "v__ = "+expr+";")
		v, _ := in.Get("v__")
		return v
	}
	for _, tc := range []struct {
		name string
		expr string
		opts []MDOption
		want string
	}{
		{"integer matrix", "[1 2 3; 4 5 6]", nil,
			"| 1 | 2 | 3 |\n|--:|--:|--:|\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n"},
		{"per-column format", "[1 0.5 1e6+0.5; 20 0.25 2; -3 pi 1e-7]", nil,
			"| 1 | 2 | 3 |\n|--:|--:|--:|\n" +
				"| 1 | 0.5000 | 1.0000e+06 |\n" +
				"| 20 | 0.2500 | 2.0000e+00 |\n" +
				"| -3 | 3.1416 | 1.0000e-07 |\n"},
		{"special values", "[NaN Inf; -Inf 0.5]", nil,
			"| 1 | 2 |\n|--:|--:|\n| NaN | Inf |\n| -Inf | 0.5000 |\n"},
		{"scalar", "pi", nil, "| 1 |\n|--:|\n| 3.1416 |\n"},
		{"long", "[pi; 1/3]", []MDOption{MDFormatLong()},
			"| 1 |\n|--:|\n| 3.141592653589793 |\n| 0.3333333333333333 |\n"},
		{"complex", "[1+2i 0.5-1.5i]", nil,
			"| 1 | 2 |\n|--:|--:|\n| 1 + 2i | 0.5000 - 1.5000i |\n"},
		{"logical", "[true false]", nil, "| 1 | 2 |\n|--:|--:|\n| 1 | 0 |\n"},
		{"int8", "int8([-128 127])", nil, "| 1 | 2 |\n|--:|--:|\n| -128 | 127 |\n"},
		{"uint64 exact", "intmax('uint64')", nil, "| 1 |\n|--:|\n| 18446744073709551615 |\n"},
		{"int64 exact", "[intmin('int64') int64(9007199254740993)]", nil,
			"| 1 | 2 |\n|--:|--:|\n| -9223372036854775808 | 9007199254740993 |\n"},
		{"single", "single([1.5 2.25])", nil, "| 1 | 2 |\n|--:|--:|\n| 1.5000 | 2.2500 |\n"},
		{"column names", "[1 2; 3 4]", []MDOption{MDColumnNames("x", "y|z")},
			"| x | y\\|z |\n|--:|--:|\n| 1 | 2 |\n| 3 | 4 |\n"},
		{"row names", "[1 2; 3 4]", []MDOption{MDRowNames("first", "second"), MDColumnNames("a", "b")},
			"|   | a | b |\n|:--|--:|--:|\n| first | 1 | 2 |\n| second | 3 | 4 |\n"},
		{"row numbers", "[10; 20]", []MDOption{MDRowNumbers()},
			"|   | 1 |\n|--:|--:|\n| 1 | 10 |\n| 2 | 20 |\n"},
		{"char matrix", "['abc'; 'd|f']", nil, "|   |\n|:--|\n| abc |\n| d\\|f |\n"},
		{"string", "'hello'", []MDOption{MDColumnNames("text")}, "| text |\n|:--|\n| hello |\n"},
		{"cellstr", "{'a', 'b'; 'c', 'd'}", nil, "| 1 | 2 |\n|:--|:--|\n| a | b |\n| c | d |\n"},
		{"mixed cell", "{1, 'two', [1 2 3]; {4}, struct('a', 1), @sin; [], true, zeros(2, 0)}", nil,
			"| 1 | 2 | 3 |\n|:--|:--|:--|\n" +
				"| 1 | two | \\[1x3 double\\] |\n" +
				"| {1x1 cell} | \\[1x1 struct\\] | @sin |\n" +
				"| \\[\\](0x0) | 1 | \\[\\](2x0) |\n"},
		{"numeric cell column", "{1.5; 2; -3}", nil, "| 1 |\n|--:|\n| 1.5000 |\n| 2 |\n| -3 |\n"},
		{"struct array", "struct('name', {'Ann', 'Bob'}, 'age', {31, 4.5})", nil,
			"| name | age |\n|:--|--:|\n| Ann | 31 |\n| Bob | 4.5000 |\n"},
		{"scalar struct", "struct('title', 'T', 'n', 3, 'data', [1 2 3])", nil,
			"| field | value |\n|:--|:--|\n| title | T |\n| n | 3 |\n| data | \\[1x3 double\\] |\n"},
		{"map", "containers.Map({'b', 'a'}, {2, 'x'})", nil,
			"| key | value |\n|:--|:--|\n| a | x |\n| b | 2 |\n"},
		{"numeric map", "containers.Map([3 1], [30 10])", []MDOption{MDColumnNames("id", "score")},
			"| id | score |\n|--:|--:|\n| 1 | 10 |\n| 3 | 30 |\n"},
		{"escaping", "{'a|b', 'back\\slash', sprintf('two\\nlines'), '<b>*x*</b> _y_ `c` [l](u) ~s~ $m$ &amp; #h', sprintf('tab\\there\\r\\nend\\x01')}", nil,
			"| 1 | 2 | 3 | 4 | 5 |\n|:--|:--|:--|:--|:--|\n" +
				"| a\\|b | back\\\\slash | two<br>lines | \\<b\\>\\*x\\*\\</b\\> \\_y\\_ \\`c\\` \\[l\\](u) \\~s\\~ \\$m\\$ \\&amp; \\#h | tab here<br>end |\n"},
		{"row cap", "(1:7)'", []MDOption{MDMaxRows(3)},
			"| 1 |\n|--:|\n| 1 |\n| 2 |\n| 3 |\n\n… 4 more rows\n"},
		{"row cap singular", "(1:4)'", []MDOption{MDMaxRows(3)},
			"| 1 |\n|--:|\n| 1 |\n| 2 |\n| 3 |\n\n… 1 more row\n"},
		{"column cap", "[1:5; 6:10]", []MDOption{MDMaxCols(2)},
			"| 1 | 2 | … |\n|--:|--:|:--|\n| 1 | 2 | … |\n| 6 | 7 | … |\n\n… 3 more columns\n"},
		{"both caps", "magic(4)", []MDOption{MDMaxRows(1), MDMaxCols(1)},
			"| 1 | … |\n|--:|:--|\n| 16 | … |\n\n… 3 more rows, 3 more columns\n"},
		{"empty rows", "zeros(0, 2)", nil, "| 1 | 2 |\n|--:|--:|\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MarkdownTable(eval(tc.expr), tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("MarkdownTable(%s):\n--- got\n%s--- want\n%s", tc.expr, got, tc.want)
			}
		})
	}

	// errors
	for _, tc := range []struct {
		expr string
		opts []MDOption
	}{
		{"zeros(2, 2, 2)", nil},
		{"@sin", nil},
		{"zeros(3, 0)", nil},
		{"cell(2, 0)", nil},
		{"cell(2, 2, 2)", nil},
		{"[1 2; 3 4]", []MDOption{MDColumnNames("only one")}},
		{"[1 2; 3 4]", []MDOption{MDRowNames("a", "b", "c")}},
		{"struct('a', {})", []MDOption{MDColumnNames("x", "y")}},
	} {
		if got, err := MarkdownTable(eval(tc.expr), tc.opts...); err == nil {
			t.Errorf("MarkdownTable(%s) succeeded:\n%s", tc.expr, got)
		}
	}
	if _, err := MarkdownTable(nil); err == nil {
		t.Error("MarkdownTable(nil) succeeded")
	}

	// default caps
	got, err := MarkdownTable(eval("zeros(1500, 60)"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(got, "\n"); n != MDDefaultMaxRows+4 || !strings.HasSuffix(got, "\n… 500 more rows, 10 more columns\n") {
		t.Errorf("default caps: %d lines, tail %q", n, got[len(got)-60:])
	}
	if cols := strings.Count(strings.SplitN(got, "\n", 2)[0], "|") - 1; cols != MDDefaultMaxCols+1 {
		t.Errorf("default caps: %d columns", cols)
	}
	// a very long cell is cut
	long, err := MarkdownTable(eval("{repmat('x', 1, 5000)}"))
	if err != nil || len(long) > 2200 || !strings.Contains(long, "x… |") {
		t.Errorf("long cell: %d bytes, %v", len(long), err)
	}
	// invalid UTF-8 never reaches the document
	bad, err := MarkdownTable(eval("char([104 255 105])"))
	if err != nil || !strings.Contains(bad, "h�i") {
		t.Errorf("invalid UTF-8: %q, %v", bad, err)
	}
	// a huge value costs only what is shown
	if _, err := MarkdownTable(eval("zeros(3000, 3000)"), MDMaxRows(5), MDMaxCols(5)); err != nil {
		t.Error(err)
	}
}

func ExampleMarkdownTable() {
	in := New()
	in.Eval(bg, `
		A = [1 2.5; 3 4.25];
		people = struct('name', {'Ann', 'Bob'}, 'age', {31, 45});
	`)
	a, _ := in.Get("A")
	md, _ := MarkdownTable(a, MDColumnNames("n", "price"), MDRowNames("first", "second"))
	fmt.Print(md)
	fmt.Println()
	p, _ := in.Get("people")
	md, _ = MarkdownTable(p)
	fmt.Print(md)
	// Output:
	// |   | n | price |
	// |:--|--:|--:|
	// | first | 1 | 2.5000 |
	// | second | 3 | 4.2500 |
	//
	// | name | age |
	// |:--|--:|
	// | Ann | 31 |
	// | Bob | 45 |
}
