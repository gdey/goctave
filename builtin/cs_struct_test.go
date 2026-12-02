package builtin_test

import "testing"

func TestCsStruct(t *testing.T) {
	const pairs = `struct: additional arguments must occur as "field", VALUE pairs`
	csRunCases(t, []csCase{
		{"no args", "s = struct(); printf('%d ', size(s), numfields(s), isstruct(s));", "1 1 0 1 "},
		{"pairs", "s = struct('a', 1, 'b', 'str'); printf('%d %s', s.a, s.b);", "1 str"},
		{"field order", "s = struct('z', 1, 'a', 2, 'm', 3); f = fieldnames(s); printf('%s', f{:});", "zam"},
		{"cell makes array", "t = struct('a', {1, 2, 3}, 'b', 'x'); printf('%d ', size(t), t(3).a); printf('%s', t(2).b);", "1 3 3 x"},
		{"cell shape kept", "t = struct('a', {1; 2}); printf('%d ', size(t));", "2 1 "},
		{"scalar cell expands", "t = struct('a', {1, 2}, 'b', {5}); printf('%d ', t(1).b, t(2).b);", "5 5 "},
		{"literal cell field", "u = struct('a', {{1, 2}}); printf('%d %d %s', size(u), class(u.a));", "1 1 cell"},
		{"empty cell", "e = struct('a', {}); f = fieldnames(e); printf('%d %d %d %s', size(e), isstruct(e), f{1});", "0 0 1 a"},
		{"copy of struct", "s.x = 4; t = struct(s); t.x = 5; printf('%d %d', s.x, t.x);", "4 5"},
		{"value semantics", "v = [1 2 3]; s = struct('v', v); v(1) = 9; printf('%d ', s.v);", "1 2 3 "},
		csErrCase("odd args", "struct('a')", pairs),
		csErrCase("non-string field", "struct(1, 2)", pairs),
		csErrCase("dimension mismatch", "struct('a', {1, 2}, 'b', {1, 2, 3})", "struct: dimensions of parameter 2 do not match those of parameter 4"),
	})
}

func TestCsFields(t *testing.T) {
	csRunCases(t, []csCase{
		{"fieldnames", "f = fieldnames(struct('b', 1, 'a', 2)); printf('%d %d %s %s', size(f), f{:});", "2 1 b a"},
		{"fieldnames none", "f = fieldnames(struct()); printf('%d %d %s', size(f), class(f));", "0 1 cell"},
		csErrCase("fieldnames non-struct", "fieldnames(3)", "fieldnames: Invalid input argument"),
		{"numfields", "printf('%d ', numfields(struct('a', 1, 'b', 2)), numfields(struct('a', {1, 2})));", "2 1 "},
		csErrCase("numfields not a struct", "numfields(5)", "numfields: argument must be a struct"),
		{"rmfield", "s = struct('a', 1, 'b', 2, 'c', 3); r = rmfield(s, 'b'); f = fieldnames(r); printf('%s', f{:}); printf(' %d', numfields(s));", "ac 3"},
		{"rmfield cell", "s = struct('a', 1, 'b', 2, 'c', 3); r = rmfield(s, {'a', 'c'}); f = fieldnames(r); printf('%s', f{:});", "b"},
		{"rmfield array", "s = struct('a', {1, 2}, 'b', 0); r = rmfield(s, 'b'); printf('%d ', size(r), numfields(r), r(2).a);", "1 2 1 2 "},
		csErrCase("rmfield missing", "rmfield(struct('a', 1), 'zz')", "rmfield: structure does not contain field zz"),
		{"isfield cell form", "s = struct('a', 1, 'c', 2); printf('%d ', isfield(s, {'a', 'zz', 'c'}), isfield(s, 'a'), isfield(5, 'a'));", "1 0 1 1 0 "},
		{"setfield getfield", "s = struct('a', 1); s = setfield(s, 'c', 5); printf('%d ', getfield(s, 'c'), getfield(s, 'a'));", "5 1 "},
		{"setfield pure", "s = struct('a', 1); t = setfield(s, 'a', 2); printf('%d %d', s.a, t.a);", "1 2"},
		{"nested", "s = struct(); s = setfield(s, 'n', 'm', 7); printf('%d %d', s.n.m, getfield(s, 'n', 'm'));", "7 7"},
		{"element of field", "s = struct(); s = setfield(s, 'v', {3}, 9); printf('%d ', s.v, getfield(s, 'v', {3}));", "0 0 9 9 "},
		{"matrix index of field", "s.m = [1 2; 3 4]; printf('%d ', getfield(s, 'm', {2, 1}), getfield(s, 'm', {1, ':'}));", "3 1 2 "},
		{"struct array element", "w = struct('a', {1, 2}); w = setfield(w, {2}, 'a', 42); printf('%d ', w(2).a, getfield(w, {2}, 'a'), w(1).a);", "42 42 1 "},
		{"struct array growth", "w = struct('a', {1, 2}); w = setfield(w, {3}, 'a', {2}, 5); printf('%d ', size(w), w(3).a);", "1 3 0 5 "},
		csErrCase("getfield missing", "getfield(struct('a', 1), 'b')", "structure has no member 'b'"),
		{"orderfields", "o = struct('b', 1, 'a', 2, 'C', 3); [o2, p] = orderfields(o); f = fieldnames(o2); printf('%s', f{:}); printf(' %d', p, size(p), o2.a);", "Cab 3 2 1 3 1 2"},
		{"orderfields by cell", "o = struct('b', 1, 'a', 2, 'C', 3); [o2, p] = orderfields(o, {'a', 'b', 'C'}); f = fieldnames(o2); printf('%s', f{:}); printf(' %d', p);", "abC 2 1 3"},
		{"orderfields by struct", "o = struct('b', 1, 'a', 2); o2 = orderfields(o, struct('a', 0, 'b', 0)); f = fieldnames(o2); printf('%s', f{:}); printf(' %d', o2.b);", "ab 1"},
		{"orderfields by permutation", "o = struct('b', 1, 'a', 2, 'C', 3); o2 = orderfields(o, [3 1 2]); f = fieldnames(o2); printf('%s', f{:});", "Cba"},
		{"orderfields array", "o = struct('b', {1, 2}, 'a', {3, 4}); o2 = orderfields(o); f = fieldnames(o2); printf('%s', f{:}); printf(' %d', size(o2), o2(2).a);", "ab 1 2 4"},
	})
}

func TestCsSubs(t *testing.T) {
	csRunCases(t, []csCase{
		{"substruct", "ss = substruct('()', {1, 2}, '.', 'f'); printf('%d %d %s %s %s %d', size(ss), ss(1).type, ss(2).type, ss(2).subs, numel(ss(1).subs));", "1 2 () . f 2"},
		{"subsref paren", "m = [1 2; 3 4]; printf('%d ', subsref(m, substruct('()', {2, ':'})));", "3 4 "},
		{"subsref chain", "q.f = {10, 20}; printf('%d', subsref(q, substruct('.', 'f', '{}', {2})));", "20"},
		{"subsref manual struct", "idx.type = '()'; idx.subs = {3}; printf('%d', subsref([5 6 7], idx));", "7"},
		{"subsref handle call", "f = @(x) x + 1; printf('%d', subsref(f, substruct('()', {4})));", "5"},
		{"subsasgn paren", "m = [1 2; 3 4]; m = subsasgn(m, substruct('()', {1, 1}), 100); printf('%d ', m);", "100 3 2 4 "},
		{"subsasgn brace growth", "q.f = {10, 20}; q = subsasgn(q, substruct('.', 'f', '{}', {3}), 30); printf('%d ', numel(q.f), q.f{3});", "3 30 "},
		{"subsasgn new nested field", "q.a = 1; q = subsasgn(q, substruct('.', 'g', '.', 'h'), 2); printf('%d ', q.g.h, q.a);", "2 1 "},
		{"subsasgn delete", "m = [1 2; 3 4]; m = subsasgn(m, substruct('()', {1, ':'}), []); printf('%d ', m, size(m));", "3 4 1 2 "},
		csErrCase("substruct bad type", "substruct('[]', {1})", `substruct: TYPE must be one of "()", "{}", or "."`),
		csErrCase("substruct odd", "substruct('()')", "Invalid call to substruct"),
	})
}
