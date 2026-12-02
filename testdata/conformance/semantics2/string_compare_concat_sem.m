% char comparison, concatenation with numbers, strings in conditions
r1 = 'abc' == 'abc'
r2 = 'abc' < 'abd'
r3 = 'abc' == 'a'
r4 = 'a' == 97
r5 = 'a' + 1
r6 = ['a' 66 'c']
try, r7 = ['a', 66.7], catch err, disp(err.message); end
r8 = [65 'bc']
r9 = ['abc'; 'def']
r10 = 'a':'e'
r11 = class(['a' 66])
r13 = double(['a' true])
r14 = ['a' int8(66)]
r15 = class(['a' int8(66)])
r16 = ['a' single(66)]
r17 = class(['a' single(66)])
r18 = ['a'; 66]
r19 = [65; 'b']
r20 = {'a', 66}
r21 = ['ab', []]
r22 = ['ab'; []]
r23 = size(['', 'ab'])
try, r24 = size([''; 'ab']), catch err, disp(err.message); end
try, r25 = ['abc'; 'de'], catch err, disp(err.message); end
try, r26 = ["abc"; "de"], catch err, disp(err.message); end
try, r27 = 'abc' == 'ab', catch err, disp(err.message); end
try, r29 = double(['a' 300]), catch err, disp(err.message); end
try, r30 = double(['a' -1]), catch err, disp(err.message); end
try, r31 = double(['a' 1e10]), catch err, disp(err.message); end
try, r32 = double(['a' NaN]), catch err, disp(err.message); end
try, r33 = ['a' {1}], catch err, disp(err.message); end
try, r34 = ['a' 1+2i], catch err, disp(err.message); end
try, r35 = ['x' 65:70], catch err, disp(err.message); end
if 'abc' == 'abc', disp('strings equal elementwise'); end
if 'abc' == 'abd', disp('yes'); else, disp('abc == abd is not all true'); end
if 'a' < 'b', disp('a < b'); end
if strcmp('abc', 'abc'), disp('strcmp true'); end
try, if 'abc' == 'ab', disp('yes'); else, disp('no'); end, catch err, disp(err.message); end
r36 = 'a' * 2
r37 = 'ab' * ('cd')'
r38 = 'a' / 'b' < 1
r39 = -'a'
r40 = !'a'
r41 = 'a' & 'b'
r42 = 'abc'(2)
r43 = 'abc'([3 2 1])
r44 = upper('abc')(1)
r45 = ['abc'](end)
r46 = ('abc')' * 1
r47 = max('abc')
r48 = sort('hello')
r49 = 'b' - 'a'
r50 = class('b' - 'a')
printf("done\n");
