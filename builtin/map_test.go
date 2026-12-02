package builtin_test

import "testing"

// UNVERIFIED (whole file): Octave is not installed. The key order, Count,
// reference semantics and the "not present" / "must match" messages follow
// documented behaviour; the other error wordings, the display spacing, the
// inferred ValueType, the class of numeric keys and isequal on maps are
// best-effort and collected in value/map.go for correction.
func TestContainersMap(t *testing.T) {
	disp := func(count, kt, vt string) string {
		return "  containers.Map object with properties:\n\n    Count     : " + count +
			"\n    KeyType   : " + kt + "\n    ValueType : " + vt + "\n\n"
	}
	const badKey = "containers.Map: specified key type does not match the type of this container"
	const badVal = "containers.Map: specified value type does not match the type of this container"
	csRunCases(t, []csCase{
		{"empty display", "m = containers.Map()", "m =\n\n" + disp("0", "char", "any") + "\n"},
		{"disp", "m = containers.Map('k', 5); disp(m)", disp("1", "char", "double")},
		{"display after inserts", "m = containers.Map(); m('a') = 1; m('b') = 'x'; m", "m =\n\n" + disp("2", "char", "any") + "\n"},
		{"options form", "m = containers.Map('KeyType', 'double', 'ValueType', 'any'); printf('%s %s %d', m.KeyType, m.ValueType, m.Count);", "double any 0"},
		{"options case-insensitive", "m = containers.Map('keytype', 'int32', 'valuetype', 'char'); printf('%s %s', m.KeyType, m.ValueType);", "int32 char"},
		{"key type only", "m = containers.Map('KeyType', 'uint32'); printf('%s %s', m.KeyType, m.ValueType);", "uint32 any"},
		{"UniformValues alone is a key", "m = containers.Map('UniformValues', false); printf('%s %s %d', m.KeyType, m.ValueType, m.Count);", "char double 1"},
		{"single pair", "m = containers.Map('k', 5); printf('%d %d', m('k'), m.Count);", "5 1"},
		{"single pair any value", "m = containers.Map('a', struct('f', 1)); printf('%d %s', m('a').f, m.ValueType);", "1 any"},
		{"cell keys cell values", "m = containers.Map({'x', 'y'}, {10, 20}); printf('%d %d %d', m('x'), m('y'), m.Count);", "10 20 2"},
		{"cell keys array values", "m = containers.Map({'b', 'a', 'c'}, [2 1 3]); printf('%s', m.keys(){:}); printf('%d', m.values(){:}); printf(' %s', m.ValueType);", "abc123 double"},
		{"string values", "m = containers.Map({'a', 'b'}, {'one', 'two'}); printf('%s %s', m.ValueType, m('b'));", "char two"},
		{"mixed values", "m = containers.Map({'a', 'b'}, {1, 'x'}); printf('%s', m.ValueType);", "any"},
		{"uniform false", "m = containers.Map({'a', 'b'}, {1, 2}, 'UniformValues', false); printf('%s %d', m.ValueType, m('b'));", "any 2"},
		{"numeric key array", "m = containers.Map([3 1 2], {'c', 'a', 'b'}); printf('%s', m.values(){:}); printf(' %s %s', m.KeyType, class(m.keys(){1}));", "abc double double"},
		{"numeric keys sorted", "m = containers.Map('KeyType', 'double', 'ValueType', 'any'); m(3) = 1; m(-1) = 2; m(2.5) = 3; printf('%g ', m.keys(){:});", "-1 2.5 3 "},
		{"int key type", "m = containers.Map('KeyType', 'int32', 'ValueType', 'any'); m(5) = 1; printf('%s %d', class(keys(m){1}), m(5));", "int32 1"},
		{"keys byte order", "m = containers.Map(); m('b') = 1; m('B') = 2; m('a') = 3; m('10') = 4; m('9') = 5; printf('%s ', keys(m){:});", "10 9 B a b "},
		{"keys values shape", "m = containers.Map({'a', 'b', 'c'}, [1 2 3]); printf('%d ', size(keys(m)), size(values(m)), iscell(keys(m)));", "1 3 1 3 1 "},
		{"values for keys", "m = containers.Map({'a', 'b', 'c'}, [1 2 3]); v = values(m, {'c', 'a'}); printf('%d ', v{:}, size(v));", "3 1 1 2 "},
		{"values method with keys", "m = containers.Map({'a', 'b'}, [1 2]); v = m.values({'b'}); printf('%d', v{1});", "2"},
		{"update keeps count", "m = containers.Map(); m('a') = 1; m('a') = 2; printf('%d %d', m('a'), m.Count);", "2 1"},
		{"compound assignment", "m = containers.Map(); m('n') = 1; m('n') += 4; m('n') *= 2; printf('%d', m('n'));", "10"},
		{"count forms", "m = containers.Map({'a', 'b'}, [1 2]); printf('%d ', m.Count, m.length(), length(m), numel(m), m.numel(), isempty(m), m.isempty());", "2 2 2 1 2 0 0 "},
		{"isempty", "printf('%d %d', isempty(containers.Map()), isempty(containers.Map('a', 1)));", "1 0"},
		{"size is Count x 1", "printf('%d ', size(containers.Map({'a', 'b'}, [1 2])));", "2 1 "},
		{"isKey", "m = containers.Map({'a', 'b'}, [1 2]); printf('%d ', isKey(m, 'a'), isKey(m, 'zz'), m.isKey('b'), isKey(m, 5), class(isKey(m, 'a')) == 'logical');", "1 0 1 0 1 1 1 1 1 1 1 "},
		{"isKey cell", "m = containers.Map({'a', 'b'}, [1 2]); r = isKey(m, {'a', 'zz'; 3, 'b'}); printf('%d ', r, size(r)); printf('%s', class(r));", "1 0 0 1 2 2 logical"},
		{"isKey numeric", "m = containers.Map([1 2], {'a', 'b'}); printf('%d ', isKey(m, 1), isKey(m, 9), isKey(m, 'a'), isKey(m, {2, 3}), isKey(m, int8(2)));", "1 0 0 1 0 1 "},
		{"remove", "m = containers.Map({'a', 'b', 'c'}, [1 2 3]); remove(m, 'a'); m.remove('c'); printf('%s %d', keys(m){:}, m.Count);", "b 1"},
		{"remove cell returns map", "m = containers.Map({'a', 'b', 'c'}, [1 2 3]); r = remove(m, {'a', 'b'}); r('z') = 1; printf('%s ', keys(m){:}); printf('%s', class(r));", "c z containers.Map"},
		{"class predicates", "m = containers.Map(); printf('%s %d %d %d %d %d %d', class(m), isobject(m), isa(m, 'containers.Map'), isstruct(m), iscell(m), isnumeric(m), isobject(1));", "containers.Map 1 1 0 0 0 0"},
		{"reference copy", "m = containers.Map(); m2 = m; m2('x') = 1; printf('%d %d', m.Count, m('x'));", "1 1"},
		{"function mutates caller's map", "function add(m, k), m(k) = numel(k); end\nm = containers.Map(); add(m, 'abc'); add(m, 'de'); printf('%d %d %d', m.Count, m('abc'), m('de'));", "2 3 2"},
		{"clear keeps other references", "m = containers.Map(); m('a') = 1; n = m; clear m; n('b') = 2; printf('%d %d', n.Count, exist('m'));", "2 0"},
		{"in cell and struct", "m = containers.Map(); c = {m, 1}; s.m = m; c{1}('a') = 1; s.m('b') = 2; printf('%d %d %d', m.Count, c{1}.Count, s.m.isKey('a'));", "2 2 1"},
		{"closure captures reference", "m = containers.Map(); f = @(k) m.isKey(k); m('a') = 1; printf('%d %d', f('a'), f('b'));", "1 0"},
		{"for over keys", "m = containers.Map({'b', 'a'}, [2 1]); for k = keys(m), printf('%s=%d ', k{1}, m(k{1})); end", "a=1 b=2 "},
		{"nested value update", "m = containers.Map(); m('s') = struct('f', 1); m('s').f = 7; m('v') = [1 2 3]; m('v')(2) = 9; printf('%d ', m('s').f, m('v'));", "7 1 9 3 "},
		{"index into stored value", "m = containers.Map(); m('v') = [4 5 6]; m('c') = {1, 'two'}; printf('%d %s', m('v')(2), m('c'){2});", "5 two"},
		{"cell value stays cell", "m = containers.Map(); m('a') = {1, 2}; printf('%s %d', class(m('a')), numel(m('a')));", "cell 2"},
		{"stored value is a copy", "v = [1 2 3]; m = containers.Map(); m('v') = v; v(1) = 100; w = m('v'); w(2) = 200; printf('%d ', m('v'));", "1 2 3 "},
		{"typed values convert", "m = containers.Map('KeyType', 'char', 'ValueType', 'double'); m('a') = int8(5); m('b') = true; printf('%s %s %d', class(m('a')), class(m('b')), m('b'));", "double double 1"},
		{"vertcat merges", "a = containers.Map({'x', 'y'}, [1 2]); b = containers.Map({'y', 'z'}, [20 30]); c = [a; b]; printf('%s', keys(c){:}); printf(' %d', c('y'), c.Count, a.Count, a('y'));", "xyz 20 3 2 2"},
		{"isequal", "a = containers.Map({'x'}, {1}); b = a; c = containers.Map({'x'}, {1}); d = containers.Map({'x'}, {2}); printf('%d ', isequal(a, b), isequal(a, c), isequal(a, d), isequal(a, 1));", "1 1 0 0 "},
		{"empty string key", "m = containers.Map(); m('') = 1; printf('%d %d', m.Count, m(''));", "1 1"},
		{"keys function on a method result", "m = containers.Map({'a', 'b'}, [1 2]); printf('%d %s', numel(m.keys()), m.keys(){2});", "2 b"},
		{"anonymous string body", "m = containers.Map({'a', 'b'}, [1 2]); r = cellfun(@(k) 'x', keys(m), 'UniformOutput', false); printf('%s', r{:});", "xx"},

		csErrCase("missing key", "m = containers.Map(); m('zz')", "containers.Map: specified key <zz> does not exist"),
		{"missing key identifier", "m = containers.Map(); try, m('zz'); catch err, disp(err.identifier); end", "Octave:index-out-of-bounds\n"},
		csErrCase("missing numeric key", "m = containers.Map([1 2], {3, 4}); m(7)", "containers.Map: specified key <7> does not exist"),
		{"remove missing is not an error", "m = containers.Map({'a'}, {1}); remove(m, 'zz'); remove(m, {'a', 'zz'}); printf('%d', m.Count);", "0"},
		csErrCase("values missing", "m = containers.Map({'a'}, {1}); values(m, {'zz'})", "containers.Map: key <zz> does not exist"),
		csErrCase("numeric key on char map", "m = containers.Map(); m(5)", badKey),
		csErrCase("assign numeric key on char map", "m = containers.Map(); m(5) = 1", badKey),
		csErrCase("char key on numeric map", "m = containers.Map('KeyType', 'double', 'ValueType', 'any'); m('a') = 1", badKey),
		csErrCase("bad value type", "m = containers.Map('KeyType', 'char', 'ValueType', 'double'); m('b') = 'text'", badVal),
		csErrCase("non-scalar numeric value", "m = containers.Map('KeyType', 'char', 'ValueType', 'double'); m('b') = [1 2]", badVal),
		csErrCase("char value type", "m = containers.Map('KeyType', 'char', 'ValueType', 'char'); m('b') = 1", badVal),
		csErrCase("count mismatch", "containers.Map({'a', 'b'}, {1})", "containers.Map: the number of keys and values must match"),
		csErrCase("count mismatch array", "containers.Map({'a', 'b'}, [1 2 3])", "containers.Map: the number of keys and values must match"),
		csErrCase("bad KeyType", "containers.Map('KeyType', 'bogus', 'ValueType', 'any')", "containers.Map: unsupported KeyType"),
		csErrCase("bad ValueType", "containers.Map('KeyType', 'char', 'ValueType', 'bogus')", "containers.Map: unsupported ValueType"),
		csErrCase("values keys not a cell", "m = containers.Map({'a'}, {1}); values(m, 'a')", "containers.Map: input argument 'KeySet' must be a cell"),
		csErrCase("brace index", "m = containers.Map({'a'}, {1}); m{1}", "only '()' indexing with exactly one key is supported by containers.Map"),
		csErrCase("two keys", "m = containers.Map({'a'}, {1}); m('a', 'b')", "only '()' indexing with exactly one key is supported by containers.Map"),
		csErrCase("horzcat", "a = containers.Map(); b = containers.Map(); [a, b]", "containers.Map: horizontal concatenation is not supported by containers.Map"),
		csErrCase("keys of a non-map", "keys(5)", "'keys' undefined"),
	})
}
