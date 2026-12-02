% Oracle script for package display: run with a real GNU Octave,
%   octave --no-gui --norc --quiet oracle_cases.m > actual.txt
% and diff actual.txt against oracle_expected.txt.
% Cases marked UNVERIFIED have not been compared with a real Octave yet.
% Generated from the test tables (GOCTAVE_WRITE_ORACLE=1 go test ./display/).
1;
format short
disp('--- case C001')
try
x = {1, 'a'}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C002')
try
x = {1, [1 2 3]; 'abc', 2.5}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C003')
try
x = {}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C004')
try
x = cell(1,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C005')
try
x = cell(0,3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C006')
try
x = {{1}}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C007')
try
x = {[]}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C008')
try
x = cell(2,2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C009')
try
x = {1+2i, true, pi}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C010')
try
x = {int8([1 2])}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C011')
try
x = {[1;2]}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C012')
try
x = {'abc'; 'de'}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C013')
try
x = {{}}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C014')
try
x = {zeros(0,3)}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C015')
try
x = {1.5, 'x', [1.5 2.5]}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C016')
try
x = {1, {2, {3}}}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C017')
try
x = {@sin}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C018')
try
x = {''}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C019')
try
x = {@(x) x + 1}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C020')
try
x = {['ab';'cd']}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C021')
try
x = cell(1,1,2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C022')
try
x = {struct('a', 1)}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C023')
try
x = struct('a', 1, 'b', 'hello', 'm', [1 2; 3 4])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C024')
try
x = struct('a', 1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C025')
try
x = struct('a', 1, 't', struct('x', 2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C026')
try
x = struct('c', {{1, 'a'}})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C027')
try
x = struct('a', {1, 2, 3}, 'b', 'z')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C028')
try
x = repmat(struct('a', 1), 2, 2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C029')
try
x = struct('e', [], 'z', 1+2i, 't', true, 'f', @sin, 's', '')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C030')
try
x = struct('v', [1.5; 2.5], 'k', int8([1 2 3]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C031')
try
x = struct('p', pi, 'name', 'Bob', 'n', -3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C032')
try
x = struct()
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C033')
try
x = struct('a', {})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C034')
try
x = struct('a', {}, 'b', {})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C035')
try
x = repmat(struct(), 0, 0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C036')
try
x = struct('t', struct('a', {1, 2}))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C037')
try
x = struct('f', @(x) x + 1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C038')
try
x = struct('c', {{}})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case C039')
try
x = struct('s', ['ab';'cd'])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P001')
try
disp(5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P002')
try
disp(pi)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P003')
try
disp(-0.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P004')
try
disp(-7)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P005')
try
disp(0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P006')
try
disp(100000)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P007')
try
disp(0.1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P008')
try
disp(1e-5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P009')
try
disp(123456.789)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P010')
try
disp(NaN)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P011')
try
disp(Inf)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P012')
try
disp(-Inf)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P013')
try
format long
disp(pi)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case P014')
try
disp(single(pi))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P015')
try
disp('hello')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P016')
try
disp('a b c')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P017')
try
disp('')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P018')
try
disp("dq")
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P019')
try
disp(['abc';'def'])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P020')
try
disp([1 2 3])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P021')
try
disp([1.5 2.5])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P022')
try
disp([1 2;3 4])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P023')
try
disp([1;2;3])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P024')
try
disp(magic(3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P025')
try
disp([0.001 1000])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P026')
try
disp([NaN 1 Inf])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P027')
try
format long
disp([pi; exp(1)])
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case P028')
try
disp(true)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P029')
try
disp([true false])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P030')
try
disp(logical(eye(2)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P031')
try
disp(3+4i)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P032')
try
disp(1.5+2.5i)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P033')
try
disp([1+2i 3-4i])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P034')
try
disp(int8(5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P035')
try
disp(uint8(200))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P036')
try
disp(int8([1 2 3]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P037')
try
disp(int32([-5 10]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P038')
try
disp({1})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P039')
try
disp({1, 'a'; [1 2], {2}})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P040')
try
disp(@sin)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P041')
try
disp(@(x) x + 1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P042')
try
disp(1e10)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P043')
try
disp([])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P044')
try
disp(zeros(0,3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P045')
try
disp({})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P046')
try
disp(struct('a', 1, 'b', 'hello'))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P047')
try
disp(struct('a', {1, 2, 3}))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P048')
try
disp([1:20] + 0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case P049')
try
disp(zeros(1,2,2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S001')
try
x = 5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S002')
try
x = pi
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S003')
try
x = -0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S004')
try
x = 1e-5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S005')
try
x = 1e5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S006')
try
x = 123456.789
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S007')
try
x = pi*1e5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S008')
try
x = 0.1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S009')
try
x = 0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S010')
try
x = 1.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S011')
try
x = 10.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S012')
try
x = 100.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S013')
try
x = 1234.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S014')
try
x = 12345.678
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S015')
try
x = -123.456
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S016')
try
x = 1/3
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S017')
try
x = 0.001
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S018')
try
x = 2.5e-3
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S019')
try
x = 1e-20
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S020')
try
x = Inf
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S021')
try
x = -Inf
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S022')
try
x = NaN
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S023')
try
x = 0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S024')
try
x = -7
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S025')
try
x = 99999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S026')
try
x = 1e5+0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S027')
try
x = 1e100
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S028')
try
x = -1.5e-7
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S029')
try
x = true
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S030')
try
x = false
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S031')
try
x = 0.05
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S032')
try
x = 0.012345
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S033')
try
x = 1e10
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S034')
try
x = 1e15
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S035')
try
x = 2^53
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S036')
try
x = 1e19
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S037')
try
x = 123456789
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S038')
try
x = -0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S039')
try
x = 9.99999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S040')
try
x = 0.99999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S041')
try
format long
x = pi
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S042')
try
format long
x = exp(1)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S043')
try
format long
x = sqrt(2)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S044')
try
format long
x = 5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S045')
try
format long
x = 1e10
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S046')
try
format long
x = 0.1
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S047')
try
format long
x = -0.5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S048')
try
format long
x = 1/3
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S049')
try
format long
x = 1e-5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S050')
try
format long
x = 100.5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S051')
try
format long
x = pi*1e5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S052')
try
format long
x = 123456.789
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S053')
try
format long
x = 0.05
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S054')
try
format long
x = single(pi)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S055')
try
x = single(pi)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S056')
try
format long
x = single(0.1)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S057')
try
format long
x = single(100.5)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S058')
try
x = single(5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S059')
try
x = int8(5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S060')
try
x = int32(-42)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S061')
try
x = uint8(255)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S062')
try
x = intmax('int64')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S063')
try
x = intmax('uint64')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S064')
try
x = intmin('int64')
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S065')
try
format long
x = int8(5)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S066')
try
x = 3 + 4i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S067')
try
x = 0.5 - 1.25i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S068')
try
x = 1.5 + 2i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S069')
try
x = -1 - 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S070')
try
x = 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S071')
try
x = sqrt(-2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S072')
try
x = exp(i*pi)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S073')
try
format long
x = 1.5 + 2.5i
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case S074')
try
x = complex(NaN, 1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S075')
try
x = complex(1, Inf)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S076')
try
x = complex(1, -Inf)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S077')
try
x = 100.5 + 0.25i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S078')
try
x = 12.5 - 3.25i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S079')
try
x = 1e10 + 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S080')
try
x = 0.001 + 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S081')
try
x = 'hello'
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S082')
try
x = 'abc'
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S083')
try
x = "a b"
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S084')
try
x = ''
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S085')
try
x = ['abc';'def']
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S086')
try
x = char(zeros(0,3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S087')
try
x = char(zeros(1,0))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S088')
try
x = @sin
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S089')
try
x = @(x) x .^ 2 + 1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case S090')
try
x = @() 42
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M001')
try
x = [1 2 3]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M002')
try
x = [1.5 2.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M003')
try
x = [1 1000000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M004')
try
x = [NaN 1 Inf]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M005')
try
x = [1;2;3]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M006')
try
x = 1:5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M007')
try
x = [1 2;3 4]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M008')
try
x = magic(4)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M009')
try
x = [-1 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M010')
try
x = [-1.5 2.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M011')
try
x = [10 200;3000 4]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M012')
try
x = [0.1 0.22 0.333]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M013')
try
x = [1.5 10.5 100.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M014')
try
x = [99999 100000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M015')
try
x = [1.5; -2.25]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M016')
try
x = [0 0.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M017')
try
x = [1.5 NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M018')
try
x = [Inf -Inf]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M019')
try
x = [NaN NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M020')
try
x = [1e5 1e-5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M021')
try
x = [0.001 1000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M022')
try
x = eye(2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M023')
try
x = [0.5 0.25; 0.125 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M024')
try
x = [1 -1; -1 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M025')
try
x = [100 -200 300]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M026')
try
x = [pi; exp(1)]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M027')
try
x = [1000.5 2000.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M028')
try
x = [10.5 20.25]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M029')
try
x = [1e-3 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M030')
try
x = [0.01 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M031')
try
x = [0.05 0.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M032')
try
x = [1000.5 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M033')
try
x = [100.5 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M034')
try
x = [12345.5 1.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M035')
try
x = [0.001 0.002]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M036')
try
x = [0 1e-5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M037')
try
x = [1e100 1.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M038')
try
x = [1e10 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M039')
try
x = [1e19 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M040')
try
x = [0 -0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M041')
try
x = [NaN 1.5 -Inf]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M042')
try
x = [NaN -1000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M043')
try
x = [0 100.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M044')
try
x = [0 0.001 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M045')
try
x = [0 0.01]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M046 UNVERIFIED')
try
x = 0:2:8
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M047 UNVERIFIED')
try
x = 5:-1:1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M048 UNVERIFIED')
try
x = 0:0.25:1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M049 UNVERIFIED')
try
x = [0 0.25 0.5 0.75 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M050')
try
x = []
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M051')
try
x = zeros(2,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M052')
try
x = zeros(0,3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M053')
try
x = 1:0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M054')
try
x = zeros(0,3,2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M055')
try
x = int8(zeros(0,3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M056')
try
x = true(0,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M057')
try
x = 1:20
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M058')
try
x = [1:20] + 0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M059')
try
x = [0.1:0.1:1; 1.1:0.1:2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M060')
try
x = [100:113] + 0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M061')
try
x = (1:13) + 0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M062')
try
x = ones(1,20)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M063')
try
x = ones(1,21)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M066')
try
x = int8(1:30)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M067')
try
x = zeros(2,2,2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M068')
try
x = reshape(1:8, 2, 2, 2) / 2
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M069')
try
x = ones(1,2,1,2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M070')
try
format long
x = [1 2 3]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M071')
try
format long
x = [1.5 2.5]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M072')
try
format long
x = [pi; exp(1)]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M073')
try
format long
x = [1e-5 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M074')
try
format long
x = pi*ones(1,5)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M075')
try
format long
x = single([1.5 2.5])
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M076')
try
x = single([1.5 2.5])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M077')
try
format long
x = [10.5 2.25]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M078')
try
x = [1+2i, 3-4i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M079')
try
x = [1+2i, 3.5-1i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M080')
try
x = [1+2i; 3-4i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M081')
try
x = [-1.5+0.5i, 2.25-0.75i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M082')
try
x = [10+2i, 3-40i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M083')
try
x = [1.5, 2i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M084')
try
x = [-1-1i, 1+1i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M085')
try
format long
x = [1+2i, 3.5-1i]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case M086')
try
x = [0.001+1i, 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M087')
try
x = [0.001+1i, 2+2i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M088')
try
x = int8([1 2 3])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M089')
try
x = int32([-1 20 300])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M090')
try
x = int32([10; -200])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M091')
try
x = uint8([255 0])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M092')
try
x = int16([1 2; 3 4])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M093')
try
x = uint16([100 2; 3 40])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M094')
try
x = int8([-1 -2])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M095')
try
x = [true false true]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M096')
try
x = logical(eye(2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M097')
try
x = [true; false]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case M098')
try
format long
x = int8([1 2 3])
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case N001')
try
disp(num2str(42))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N002')
try
disp(num2str(pi))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N003')
try
disp(num2str(123.456))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N004')
try
disp(num2str(1e10))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N005')
try
disp(num2str(0.1+0.2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N006')
try
disp(num2str([1 2 3]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N007')
try
disp(num2str(-5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N008')
try
disp(num2str(0))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N009')
try
disp(num2str(1.5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N010')
try
disp(num2str(0.5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N011')
try
disp(num2str(0.1))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N012')
try
disp(num2str(-pi))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N013')
try
disp(num2str(100))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N014')
try
disp(num2str(1e5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N015')
try
disp(num2str(12345.6789))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N016')
try
disp(num2str(123456.789))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N017')
try
disp(num2str(99999.5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N018')
try
disp(num2str(1e-5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N019')
try
disp(num2str(pi, 8))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N020')
try
disp(num2str(pi, 4))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N021')
try
disp(num2str(pi, 10))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N022')
try
disp(num2str(1.23456789, 4))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N023')
try
disp(num2str(1234.5678, 2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N024')
try
disp(num2str('hello'))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N025')
try
disp(num2str(true))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N026')
try
disp(num2str(1+2i))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N027')
try
disp(num2str(3-4i))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N028')
try
disp(num2str(NaN))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N029')
try
disp(num2str(Inf))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N030')
try
disp(num2str(-Inf))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N031')
try
disp(num2str([1 2; 3 4]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N032')
try
disp(num2str(int8(5)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N033')
try
disp(num2str(uint8(200)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N034')
try
disp(num2str(single(pi)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N035')
try
disp(num2str([]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N036')
try
disp(num2str(2^53))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N037')
try
disp(num2str(42, '%d apples'))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N038')
try
disp(num2str(pi, '%.2f'))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N039')
try
disp(num2str(['ab';'cd']))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N040')
try
disp(num2str([10 200; 3 4]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N041')
try
disp(num2str([-1 2]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N042')
try
disp(num2str([1.5 2.5]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N043')
try
disp(num2str([true false]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N044')
try
disp(num2str([1 NaN]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N045')
try
disp(num2str([pi exp(1)], 3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N046')
try
disp(num2str([pi; exp(1)]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N047')
try
disp(num2str(1.23456789e-3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N048')
try
disp(num2str(123456789.123))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N049')
try
disp(num2str(1e15))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N050')
try
disp(num2str(1e-10))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N051')
try
disp(num2str(1.5-2.5i))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N052')
try
disp(num2str([1+2i 3-4i]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N053')
try
disp(num2str(pi, '%10.5f'))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N054')
try
disp(num2str([1 2 3], '%d,'))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case N055')
try
disp(num2str([1 2; 3 4], '%d '))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T001')
try
disp(mat2str([1 2;3 4]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T002')
try
disp(mat2str(5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T003')
try
disp(mat2str(pi))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T004')
try
disp(mat2str([1.5 2.5]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T005')
try
disp(mat2str([1;2;3]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T006')
try
disp(mat2str(true))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T007')
try
disp(mat2str([true false]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T008')
try
disp(mat2str(logical(eye(2))))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T009 UNVERIFIED')
try
disp(mat2str(1+2i))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T010 UNVERIFIED')
try
disp(mat2str([1+2i 3-4i]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T011 UNVERIFIED')
try
disp(mat2str(1.5-2.5i))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T012 UNVERIFIED')
try
disp(mat2str([]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T013 UNVERIFIED')
try
disp(mat2str(zeros(0,3)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T014 UNVERIFIED')
try
disp(mat2str(pi, 4))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T015 UNVERIFIED')
try
disp(mat2str([pi exp(1)], 3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T016 UNVERIFIED')
try
disp(mat2str(-0.5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T017 UNVERIFIED')
try
disp(mat2str(0.1))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T018 UNVERIFIED')
try
disp(mat2str(1/3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T019 UNVERIFIED')
try
disp(mat2str(Inf))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T020 UNVERIFIED')
try
disp(mat2str([NaN -Inf]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T021 UNVERIFIED')
try
disp(mat2str(1e10))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T022 UNVERIFIED')
try
disp(mat2str(1e-5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T023 UNVERIFIED')
try
disp(mat2str(1e20))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T024 UNVERIFIED')
try
disp(mat2str(123456789012))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T025 UNVERIFIED')
try
disp(mat2str([0.1 0.2; 0.3 0.4]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T026 UNVERIFIED')
try
disp(mat2str(int8([1 2])))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T027 UNVERIFIED')
try
disp(mat2str(int16(5)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T028 UNVERIFIED')
try
disp(mat2str(uint8([1;2])))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T029 UNVERIFIED')
try
disp(mat2str(single(pi)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T030 UNVERIFIED')
try
disp(mat2str(complex(1, NaN)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case T031 UNVERIFIED')
try
disp(mat2str(complex(1, -Inf)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F001 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F002 UNVERIFIED')
try
printf('[%s]\n', sprintf('%i', 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F003 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d,', [1 2 3]));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F004 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d and %d', 1));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F005 UNVERIFIED')
try
printf('[%s]\n', sprintf('hello'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F006 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F007 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d\n'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F008 UNVERIFIED')
try
printf('[%s]\n', sprintf('a%db%sc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F009 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F010 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.2f', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F011 UNVERIFIED')
try
printf('[%s]\n', sprintf('%10.4f|', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F012 UNVERIFIED')
try
printf('[%s]\n', sprintf('%-10.4f|', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F013 UNVERIFIED')
try
printf('[%s]\n', sprintf('%08.3f', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F014 UNVERIFIED')
try
printf('[%s]\n', sprintf('%e', 12345.678));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F015 UNVERIFIED')
try
printf('[%s]\n', sprintf('%E', 0.000123));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F016 UNVERIFIED')
try
printf('[%s]\n', sprintf('%+.2e', 12345));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F017 UNVERIFIED')
try
printf('[%s]\n', sprintf('%e', 0));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F018 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 0.0001));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F019 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 0.00001));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F020 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 100000));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F021 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 1e6));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F022 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F023 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F024 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 0));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F025 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', 123456789));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F026 UNVERIFIED')
try
printf('[%s]\n', sprintf('%G', 1e-10));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F027 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.10g', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F028 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.3g', 1234.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F029 UNVERIFIED')
try
printf('[%s]\n', sprintf('%#.3g', 1));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F030 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f', 1e10));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F031 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.0f', 2.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F032 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.0f', 3.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F033 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5d|', 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F034 UNVERIFIED')
try
printf('[%s]\n', sprintf('%-5d|', 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F035 UNVERIFIED')
try
printf('[%s]\n', sprintf('%05d', 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F036 UNVERIFIED')
try
printf('[%s]\n', sprintf('%+d', 5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F037 UNVERIFIED')
try
printf('[%s]\n', sprintf('%+d', -5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F038 UNVERIFIED')
try
printf('[%s]\n', sprintf('% d', 5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F039 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.3d', 5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F040 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 0));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F041 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', -17));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F042 UNVERIFIED')
try
printf('[%s]\n', sprintf('%x', 255));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F043 UNVERIFIED')
try
printf('[%s]\n', sprintf('%X', 255));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F044 UNVERIFIED')
try
printf('[%s]\n', sprintf('%o', 8));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F045 UNVERIFIED')
try
printf('[%s]\n', sprintf('%#x', 255));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F046 UNVERIFIED')
try
printf('[%s]\n', sprintf('%#o', 8));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F047 UNVERIFIED')
try
printf('[%s]\n', sprintf('%u', 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F048 UNVERIFIED')
try
printf('[%s]\n', sprintf('%ld', 5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F049 UNVERIFIED')
try
printf('[%s]\n', sprintf('%lu', 7));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F050 UNVERIFIED')
try
printf('[%s]\n', sprintf('%hd', 3));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F051 UNVERIFIED')
try
printf('[%s]\n', sprintf('%lf', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F052 UNVERIFIED')
try
printf('[%s]\n', sprintf('%c', 65));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F053 UNVERIFIED')
try
printf('[%s]\n', sprintf('%c%c%c', 'abc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F054 UNVERIFIED')
try
printf('[%s]\n', sprintf('%c', 'hello'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F055 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5c|', 'a'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F056 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', 'hello'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F057 UNVERIFIED')
try
printf('[%s]\n', sprintf('%10s|', 'abc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F058 UNVERIFIED')
try
printf('[%s]\n', sprintf('%-10s|', 'abc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F059 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.2s', 'hello'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F060 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', 65));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F061 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', [72 105]));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F062 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F063 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F064 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s|', 'abc', 'de'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F065 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', 'abc', 'def'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F066 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', '50%'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F067 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s %d', 'abc', 5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F068 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d %s', 1, 'abc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F069 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s-%s', 'ab', 65));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F070 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 'a'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F071 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d ', 'abc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F072 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F073 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F074 UNVERIFIED')
try
printf('[%s]\n', sprintf('%i', 0.1));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F075 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', -2.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F076 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 1e10));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F077 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 2^53));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F078 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F079 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', -Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F080 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', NaN));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F081 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f', NaN));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F082 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f', Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F083 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f', -Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F084 UNVERIFIED')
try
printf('[%s]\n', sprintf('%g', NaN));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F085 UNVERIFIED')
try
printf('[%s]\n', sprintf('%e', Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F086 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5d|', NaN));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F087 UNVERIFIED')
try
printf('[%s]\n', sprintf('%-5d|', Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F088 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5.1f|', Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F089 UNVERIFIED')
try
printf('[%s]\n', sprintf('%x', NaN));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F090 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d %s\n', 1, 'abc', 2, 'de'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F091 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s=%d;', 'a', 1, 'bc', 2));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F092 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d,%d;', [1 2;3 4]));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F093 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5.2f %5.2f\n', [1.5 2.5; 3.5 4.5]));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F094 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d: %s\n', 1, 'one'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F095 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d-%d ', 1, 2, 3, 4));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F096 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', []));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F097 UNVERIFIED')
try
printf('[%s]\n', sprintf('a%db', []));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F098 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', ''));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F099 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%s]', ''));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F100 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', true));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F101 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d %d', [true false]));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F102 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', int8(5)));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F103 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', uint8(200)));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F104 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f', single(1.5)));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F105 UNVERIFIED')
try
printf('[%s]\n', sprintf('%f %f', 1+2i));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F106 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d,', [1+2i 3-4i]));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F107 UNVERIFIED')
try
printf('[%s]\n', sprintf('%*d', 5, 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F108 UNVERIFIED')
try
printf('[%s]\n', sprintf('%-*d|', 5, 42));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F109 UNVERIFIED')
try
printf('[%s]\n', sprintf('%.*f', 2, pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F110 UNVERIFIED')
try
printf('[%s]\n', sprintf('%*.*f', 8, 3, pi));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F111 UNVERIFIED')
try
printf('[%s]\n', sprintf('%%'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F112 UNVERIFIED')
try
printf('[%s]\n', sprintf('100%%'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F113 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d%%', 50));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F114 UNVERIFIED')
try
printf('[%s]\n', sprintf('a\tb'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F115 UNVERIFIED')
try
printf('[%s]\n', sprintf('a\\b'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F116 UNVERIFIED')
try
printf('[%s]\n', sprintf('a\nb'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F117 UNVERIFIED')
try
printf('[%s]\n', sprintf('\x41\x42'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F118 UNVERIFIED')
try
printf('[%s]\n', sprintf('\101'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F119 UNVERIFIED')
try
printf('[%s]\n', sprintf('\"q\"'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F120 UNVERIFIED')
try
printf('[%s]\n', sprintf('x\ry'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F121 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d\t%d\n', 1, 2));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F123 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d %d\n', 1, 2, 3));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F124 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d\n', []));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F125 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d[%s]', 1, ''));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F126 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%s]', 'a', '', 'b'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F127 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%s]', '', 'a', ''));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F128 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%d]', 1, [], 2));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F129 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%s]', 'a', [], 'b'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F130 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%3s]', 'a', '', 'b'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F131 UNVERIFIED')
try
printf('[%s]\n', sprintf('[%d]', 1, '', 2));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F132 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s|%s|', ''));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F133 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s=%d;', '', 1, 'b', 2));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F134 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s|%s|', 'a', '', 'b'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F135 UNVERIFIED')
try
printf('[%s]\n', sprintf('abc', 1, 2));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F136 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 1e20));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F137 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 1e10+0.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F138 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 1e-5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F139 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d', 1.23456789));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F140 UNVERIFIED')
try
printf('[%s]\n', sprintf('%x', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F141 UNVERIFIED')
try
printf('[%s]\n', sprintf('%x', -1));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F142 UNVERIFIED')
try
printf('[%s]\n', sprintf('%u', -1));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F143 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5d|', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F144 UNVERIFIED')
try
printf('[%s]\n', sprintf('%c', 1.5));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F145 UNVERIFIED')
try
printf('[%s]\n', sprintf('%s', -1));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F146 UNVERIFIED')
try
printf('[%s]\n', sprintf('%5s|', 65));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F147 UNVERIFIED')
try
printf('[%s]\n', sprintf('%d%s', 'abc'));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F148 UNVERIFIED')
try
printf('[%s]\n', sprintf('%+d', Inf));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case F149 UNVERIFIED')
try
printf('[%s]\n', sprintf('%05d', NaN));
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X001 UNVERIFIED')
try
x = 999999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X002 UNVERIFIED')
try
x = 1000000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X003 UNVERIFIED')
try
x = 1234567
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X004 UNVERIFIED')
try
x = 12345678
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X005 UNVERIFIED')
try
x = -100000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X006 UNVERIFIED')
try
x = -999999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X007 UNVERIFIED')
try
x = -1234567
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X008 UNVERIFIED')
try
x = 123456
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X009 UNVERIFIED')
try
x = 99999.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X010 UNVERIFIED')
try
x = 9999.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X011 UNVERIFIED')
try
x = 99999.9
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X012 UNVERIFIED')
try
x = 100000.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X013 UNVERIFIED')
try
x = 0.002
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X014 UNVERIFIED')
try
x = 0.009
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X015 UNVERIFIED')
try
x = 0.01
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X016 UNVERIFIED')
try
x = 0.0999999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X017 UNVERIFIED')
try
x = 0.099
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X018 UNVERIFIED')
try
x = 0.999999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X019 UNVERIFIED')
try
x = 999.99999
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X020 UNVERIFIED')
try
x = -0.001
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X021 UNVERIFIED')
try
x = -0.05
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X022 UNVERIFIED')
try
x = -12345.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X023 UNVERIFIED')
try
x = 1e-5+1e-10
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X024 UNVERIFIED')
try
format long
x = 0.5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X025 UNVERIFIED')
try
format long
x = 0.01
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X026 UNVERIFIED')
try
format long
x = 0.001
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X027 UNVERIFIED')
try
format long
x = 10.5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X028 UNVERIFIED')
try
format long
x = 12345.678
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X029 UNVERIFIED')
try
format long
x = 100000
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X030 UNVERIFIED')
try
format long
x = 123456789
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X031 UNVERIFIED')
try
format long
x = 123456789012345
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X032 UNVERIFIED')
try
format long
x = 1e15
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X033 UNVERIFIED')
try
format long
x = 1234567890123456
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X034 UNVERIFIED')
try
format long
x = 2^53
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X035 UNVERIFIED')
try
format long
x = 1e16
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X036 UNVERIFIED')
try
format long
x = 1e17
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X037 UNVERIFIED')
try
format long
x = 1e15+0.5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X038 UNVERIFIED')
try
format long
x = 99999.5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X039 UNVERIFIED')
try
format long
x = -pi
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X040 UNVERIFIED')
try
format long
x = 1e5/3
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X041 UNVERIFIED')
try
format long
x = NaN
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X042 UNVERIFIED')
try
x = single(0.05)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X043 UNVERIFIED')
try
x = single(100000)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X044 UNVERIFIED')
try
x = single(1234567)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X045 UNVERIFIED')
try
x = single(1e10)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X046 UNVERIFIED')
try
x = single(12345.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X047 UNVERIFIED')
try
format long
x = single(0.05)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X048 UNVERIFIED')
try
format long
x = single(0.001)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X049 UNVERIFIED')
try
format long
x = single(10.5)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X050 UNVERIFIED')
try
format long
x = single(12345.5)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X051 UNVERIFIED')
try
format long
x = single(1234567)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X052 UNVERIFIED')
try
format long
x = single(123456789)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X053 UNVERIFIED')
try
format long
x = single(1e10)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X054 UNVERIFIED')
try
format long
x = single([10.5 2.25])
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X055 UNVERIFIED')
try
format long
x = single([0.05 1])
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X056 UNVERIFIED')
try
x = single([1 2 3])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X057 UNVERIFIED')
try
x = single([1.5 NaN Inf])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X058 UNVERIFIED')
try
x = [1 999999]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X059 UNVERIFIED')
try
x = [1 1234567]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X060 UNVERIFIED')
try
x = [1000000 2000000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X061 UNVERIFIED')
try
x = [1 12345678]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X062 UNVERIFIED')
try
x = [-100000 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X063 UNVERIFIED')
try
x = [-999999 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X064 UNVERIFIED')
try
x = [-1000000 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X065 UNVERIFIED')
try
x = [123456; -654321]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X066 UNVERIFIED')
try
x = [1 2; 3 4] * 1e5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X067 UNVERIFIED')
try
x = [1 2; 3 4] * 1e6
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X068 UNVERIFIED')
try
format long
x = [1e10 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X069 UNVERIFIED')
try
format long
x = [1e15 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X070 UNVERIFIED')
try
format long
x = [1e16 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X071 UNVERIFIED')
try
format long
x = [123456789 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X072 UNVERIFIED')
try
x = [99999.5 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X073 UNVERIFIED')
try
x = [0.5 100000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X074 UNVERIFIED')
try
x = [1 2.5 1000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X075 UNVERIFIED')
try
x = [1 2.5 10000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X076 UNVERIFIED')
try
x = [1 2.5 100000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X077 UNVERIFIED')
try
x = [0.01 0.02]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X078 UNVERIFIED')
try
x = [0.011 0.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X079 UNVERIFIED')
try
x = [0.1 99.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X080 UNVERIFIED')
try
x = [0.01 99.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X081 UNVERIFIED')
try
x = [0.5 999.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X082 UNVERIFIED')
try
x = [0.05 999.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X083 UNVERIFIED')
try
x = [1e5+0.5 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X084 UNVERIFIED')
try
x = [1e-10 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X085 UNVERIFIED')
try
x = [1e-10 0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X086 UNVERIFIED')
try
x = [0.001 0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X087 UNVERIFIED')
try
x = [0 0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X088 UNVERIFIED')
try
x = [0; 0.05; 12.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X089 UNVERIFIED')
try
x = [1.5 2.5; 1000.5 4]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X090 UNVERIFIED')
try
x = [1e5 2e5] + 0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X091 UNVERIFIED')
try
x = [1e-200 1e200]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X092 UNVERIFIED')
try
x = [1e-200 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X093 UNVERIFIED')
try
x = [-0.001 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X094 UNVERIFIED')
try
x = [-1.5 -2.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X095 UNVERIFIED')
try
x = [-10.5 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X096 UNVERIFIED')
try
x = [-100.5 2.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X097 UNVERIFIED')
try
x = [-1000.5 2.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X098 UNVERIFIED')
try
x = [-0 1.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X099 UNVERIFIED')
try
x = [0 -1.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X100 UNVERIFIED')
try
x = [-1e-5 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X101 UNVERIFIED')
try
x = [-1; -22; -333]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X102 UNVERIFIED')
try
x = [-99999 -100000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X103 UNVERIFIED')
try
x = [NaN 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X104 UNVERIFIED')
try
x = [1 NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X105 UNVERIFIED')
try
x = [NaN 1 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X106 UNVERIFIED')
try
x = [1 NaN 1000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X107 UNVERIFIED')
try
x = [NaN 1000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X108 UNVERIFIED')
try
x = [1000 NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X109 UNVERIFIED')
try
x = [-1000 NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X110 UNVERIFIED')
try
x = [NaN 100000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X111 UNVERIFIED')
try
x = [NaN 1e10]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X112 UNVERIFIED')
try
x = [1e10 NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X113 UNVERIFIED')
try
x = [NaN -5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X114 UNVERIFIED')
try
x = [NaN; 12345; 5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X115 UNVERIFIED')
try
x = [5; NaN; 12345]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X116 UNVERIFIED')
try
x = [NaN 0.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X117 UNVERIFIED')
try
x = [NaN 0.001]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X118 UNVERIFIED')
try
x = [Inf 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X119 UNVERIFIED')
try
x = [1 Inf]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X120 UNVERIFIED')
try
x = [-Inf 1.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X121 UNVERIFIED')
try
x = [Inf 1000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X122 UNVERIFIED')
try
x = [Inf 100000]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X123 UNVERIFIED')
try
x = [Inf 12345.5]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X124 UNVERIFIED')
try
x = [NaN Inf]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X125 UNVERIFIED')
try
x = [Inf Inf]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X126 UNVERIFIED')
try
x = [NaN; Inf; 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X127 UNVERIFIED')
try
x = [NaN NaN; NaN NaN]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X128 UNVERIFIED')
try
x = [Inf 0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X129 UNVERIFIED')
try
x = [NaN 0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X130 UNVERIFIED')
try
format long
x = [NaN 1.5]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X131 UNVERIFIED')
try
format long
x = [NaN 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X132 UNVERIFIED')
try
format long
x = [Inf 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X133 UNVERIFIED')
try
format long
x = [1 2.5]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X134 UNVERIFIED')
try
format long
x = [0.5 100]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X135 UNVERIFIED')
try
format long
x = [0.05 1]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X136 UNVERIFIED')
try
format long
x = [0 0.5]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X137 UNVERIFIED')
try
format long
x = [0 0.05]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X138 UNVERIFIED')
try
format long
x = [123456 1.5]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X139 UNVERIFIED')
try
format long
x = [1:12] / 2
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X140 UNVERIFIED')
try
format long
x = [1:30] + 0
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X141 UNVERIFIED')
try
x = int8([-128 127])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X142 UNVERIFIED')
try
x = uint8([0 255; 7 8])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X143 UNVERIFIED')
try
x = int16([100 -5; 7 8])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X144 UNVERIFIED')
try
x = [intmax('int32') intmin('int32')]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X145 UNVERIFIED')
try
x = [intmax('int64') intmin('int64')]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X146 UNVERIFIED')
try
x = [intmax('uint64') 0]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X147 UNVERIFIED')
try
x = int8(-5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X148 UNVERIFIED')
try
x = uint16(65535)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X149 UNVERIFIED')
try
x = int32([1; -22; 333])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X150 UNVERIFIED')
try
x = int8([0 0])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X151 UNVERIFIED')
try
x = -int16(1:25)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X152 UNVERIFIED')
try
x = int32(1:20) * 1000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X153 UNVERIFIED')
try
x = true(2,3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X154 UNVERIFIED')
try
x = [1 2 3] > 2
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X155 UNVERIFIED')
try
x = true(1,30)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X156 UNVERIFIED')
try
x = 0:5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X157 UNVERIFIED')
try
x = -2:2
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X158 UNVERIFIED')
try
x = 0:-1:-4
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X159 UNVERIFIED')
try
x = -5:-1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X160 UNVERIFIED')
try
x = 10:10:100
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X161 UNVERIFIED')
try
x = 1:4:10
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X162 UNVERIFIED')
try
x = 0:3:10
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X163 UNVERIFIED')
try
x = 8:3:99
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X164 UNVERIFIED')
try
x = 99:-3:8
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X165 UNVERIFIED')
try
x = 1:1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X166 UNVERIFIED')
try
x = 2.5:2.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X167 UNVERIFIED')
try
x = 0:100000:500000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X168 UNVERIFIED')
try
x = 0:1e6:3e6
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X169 UNVERIFIED')
try
x = 1e5:1e5:5e5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X170 UNVERIFIED')
try
x = 0:0.1:0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X171 UNVERIFIED')
try
x = 1:0.5:3
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X172 UNVERIFIED')
try
x = 0.5:1:4.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X173 UNVERIFIED')
try
x = -1:0.5:1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X174 UNVERIFIED')
try
x = 0:-0.25:-1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X175 UNVERIFIED')
try
x = 1:-0.5:-1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X176 UNVERIFIED')
try
x = -3:0.5:-1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X177 UNVERIFIED')
try
x = 0:0.3:1
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X178 UNVERIFIED')
try
x = 1:0.3:10
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X179 UNVERIFIED')
try
x = 9.5:0.25:10.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X180 UNVERIFIED')
try
x = 100:0.5:102
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X181 UNVERIFIED')
try
x = 1000:0.5:1002
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X182 UNVERIFIED')
try
x = 99999:0.5:100000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X183 UNVERIFIED')
try
x = 0:0.01:0.05
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X184 UNVERIFIED')
try
x = 0:0.001:0.003
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X185 UNVERIFIED')
try
x = 0.01:0.01:0.05
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X186 UNVERIFIED')
try
x = 0:0.25:5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X187 UNVERIFIED')
try
x = -10:10
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X188 UNVERIFIED')
try
format long
x = 0:0.25:1
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X189 UNVERIFIED')
try
format long
x = 1:5
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X190 UNVERIFIED')
try
x = (0:0.25:1)'
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X191 UNVERIFIED')
try
x = (0:0.25:1) + 0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X192 UNVERIFIED')
try
x = -(0:0.25:1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X193 UNVERIFIED')
try
r = 0:0.25:1; x = r(1:3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X194 UNVERIFIED')
try
r = 0:0.25:1; x = r
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X195 UNVERIFIED')
try
x = {0:0.25:1}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X196 UNVERIFIED')
try
x = struct('r', 0:0.25:1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X197 UNVERIFIED')
try
disp(0:0.25:1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X198 UNVERIFIED')
try
disp(1:5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X199 UNVERIFIED')
try
disp(0:0.25:5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X200 UNVERIFIED')
try
x = eye(3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X201 UNVERIFIED')
try
x = eye(2) * 2.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X202 UNVERIFIED')
try
x = eye(2) * 0.001
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X203 UNVERIFIED')
try
x = -eye(2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X204 UNVERIFIED')
try
x = eye(2) * 1e6
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X205 UNVERIFIED')
try
x = eye(1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X206 UNVERIFIED')
try
format long
x = eye(2)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X207 UNVERIFIED')
try
disp(eye(2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X208 UNVERIFIED')
try
disp(eye(2) * 2.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X209 UNVERIFIED')
try
x = {eye(2)}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X210 UNVERIFIED')
try
x = eye(2) + 0
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X211 UNVERIFIED')
try
x = 1 + 0.5i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X212 UNVERIFIED')
try
x = 100000 + 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X213 UNVERIFIED')
try
x = 1234567 + 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X214 UNVERIFIED')
try
x = 0.05 + 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X215 UNVERIFIED')
try
x = 0.001 + 0.002i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X216 UNVERIFIED')
try
x = 1e5 + 0.5i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X217 UNVERIFIED')
try
x = 1000.5 + 2i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X218 UNVERIFIED')
try
x = -0.5 - 0.25i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X219 UNVERIFIED')
try
x = -100 + 5i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X220 UNVERIFIED')
try
x = complex(NaN, NaN)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X221 UNVERIFIED')
try
x = complex(Inf, 1.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X222 UNVERIFIED')
try
x = complex(-Inf, -Inf)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X223 UNVERIFIED')
try
x = complex(1.5, NaN)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X224 UNVERIFIED')
try
x = complex(0, 0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X225 UNVERIFIED')
try
x = complex(1, -0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X226 UNVERIFIED')
try
x = complex(0, 0.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X227 UNVERIFIED')
try
x = 1e100 + 1i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X228 UNVERIFIED')
try
format long
x = 3 + 4i
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X229 UNVERIFIED')
try
format long
x = 0.05 + 1i
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X230 UNVERIFIED')
try
format long
x = 10.5 + 1i
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X231 UNVERIFIED')
try
x = single(1.5 + 2.5i)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X232 UNVERIFIED')
try
x = [1+2i, 3.5+1e5i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X233 UNVERIFIED')
try
x = [0.001+0.001i, 1+1i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X234 UNVERIFIED')
try
x = [1e6+1i, 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X235 UNVERIFIED')
try
x = [100000+1i, 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X236 UNVERIFIED')
try
x = [complex(NaN,1), 2+2i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X237 UNVERIFIED')
try
x = [complex(Inf,1), 2+2i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X238 UNVERIFIED')
try
x = [complex(1.5,NaN), 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X239 UNVERIFIED')
try
x = [complex(1.5,-Inf), 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X240 UNVERIFIED')
try
x = [1+2i; -3-4i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X241 UNVERIFIED')
try
x = [100+2i; 3-4.5i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X242 UNVERIFIED')
try
x = [1+2i, 3-4i; -5+6i, 7]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X243 UNVERIFIED')
try
x = [0.5+100.5i, 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X244 UNVERIFIED')
try
x = [1000.5+1i, 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X245 UNVERIFIED')
try
x = [0.05+1i, 1+1i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X246 UNVERIFIED')
try
x = [1i, 2i]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X247 UNVERIFIED')
try
x = [0.5i, 2]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X248 UNVERIFIED')
try
x = (1:8) + (1:8)*i
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X249 UNVERIFIED')
try
x = ((1:6) + (1:6)*i) / 2
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X250 UNVERIFIED')
try
format long
x = [1+2i, 3-4i]
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X251 UNVERIFIED')
try
x = [1e-5+1i, 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X252 UNVERIFIED')
try
x = [1e100+1i, 1]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X253 UNVERIFIED')
try
x = [1:20; 21:40]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X254 UNVERIFIED')
try
x = -(1:20)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X255 UNVERIFIED')
try
x = (1:10) * 1e5 + 0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X256 UNVERIFIED')
try
x = (1:10) * 100.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X257 UNVERIFIED')
try
x = (1:27) * 100
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X258 UNVERIFIED')
try
x = [NaN 1:20]
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X259 UNVERIFIED')
try
x = (1:16) * 1000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X260 UNVERIFIED')
try
x = (1:17) * 1000
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X261 UNVERIFIED')
try
x = ones(1,8) * 0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X262 UNVERIFIED')
try
x = ones(1,9) * 0.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X263 UNVERIFIED')
try
x = ones(2,3,2) * 1.5
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X264 UNVERIFIED')
try
x = int8(ones(2,2,2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X265 UNVERIFIED')
try
x = zeros(3,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X266 UNVERIFIED')
try
x = zeros(0,0,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X267 UNVERIFIED')
try
x = single([])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X268 UNVERIFIED')
try
x = true(2,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X269 UNVERIFIED')
try
x = char(zeros(3,0))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X270 UNVERIFIED')
try
x = char(zeros(0,0))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X271 UNVERIFIED')
try
x = ""
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X272 UNVERIFIED')
try
x = cell(3,0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X273 UNVERIFIED')
try
x = cell(0,3,2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X274 UNVERIFIED')
try
x = struct('a', cell(0,3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X275 UNVERIFIED')
try
x = struct('a', {{}})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X276 UNVERIFIED')
try
x = complex(zeros(0,3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X277 UNVERIFIED')
try
disp(zeros(3,0))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X278 UNVERIFIED')
try
disp(1:0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X279 UNVERIFIED')
try
disp(cell(2,0))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X280 UNVERIFIED')
try
disp(char(zeros(0,3)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X281 UNVERIFIED')
try
disp(struct('a', {}))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X282 UNVERIFIED')
try
x = {1, {2, 'a'; [1 2 3], {}}}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X283 UNVERIFIED')
try
x = {[1.5 2.5; 3 4]}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X284 UNVERIFIED')
try
x = {true, int8(5), single(2.5)}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X285 UNVERIFIED')
try
x = {[true false], int8([1 -2])}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X286 UNVERIFIED')
try
x = {-1, -1.5, [-1 2]}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X287 UNVERIFIED')
try
x = {1e10, 0.001, NaN, -Inf}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X288 UNVERIFIED')
try
x = {[1+2i 3-4i], 0.5i}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X289 UNVERIFIED')
try
x = {zeros(2,0), '', {}, cell(1,0)}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X290 UNVERIFIED')
try
x = {1:20}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X291 UNVERIFIED')
try
x = {{{}}}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X292 UNVERIFIED')
try
x = {{1, 2}, {3; 4}}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X293 UNVERIFIED')
try
x = {struct('a', {1, 2})}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X294 UNVERIFIED')
try
x = {struct('a', 1, 'b', {{2, 'c'}})}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X295 UNVERIFIED')
try
x = {zeros(2,2,2)}
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X296 UNVERIFIED')
try
x = struct('m', [1.5 2.5; 3 4], 'c', {{1, 'two'}}, 's', struct('t', struct('u', 5)))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X297 UNVERIFIED')
try
x = struct('c', {{1, {2, [3 4]}}})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X298 UNVERIFIED')
try
x = struct('z', 0.5i, 'b', [true false], 'e', zeros(0,3))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X299 UNVERIFIED')
try
x = struct('n', zeros(1,2,2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X300 UNVERIFIED')
try
x = struct('s', struct('a', {}))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X301 UNVERIFIED')
try
x = struct('w', 1:20)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X302 UNVERIFIED')
try
x = repmat(struct('a', 1, 'b', 2), 3, 1)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X303 UNVERIFIED')
try
x = repmat(struct(), 1, 3)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X304 UNVERIFIED')
try
x = repmat(struct('a', 1), 2, 2, 2)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X305')
try
disp({})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X306 UNVERIFIED')
try
disp({1, 'a', [1 2; 3 4]})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X307 UNVERIFIED')
try
disp(struct())
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X308 UNVERIFIED')
try
disp(struct('a', 1, 's', struct('b', [1 2])))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X309 UNVERIFIED')
try
disp(struct('c', {{1, 2}}))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X310 UNVERIFIED')
try
disp({struct('a', 1)})
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X311 UNVERIFIED')
try
disp(-0)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X312 UNVERIFIED')
try
disp(1e5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X313 UNVERIFIED')
try
disp(1234567)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X314 UNVERIFIED')
try
disp(0.001)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X315 UNVERIFIED')
try
disp([1.5 NaN])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X316 UNVERIFIED')
try
disp([1e10 1])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X317 UNVERIFIED')
try
disp(int8([1; 2]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X318 UNVERIFIED')
try
disp(int32([-5; 10]))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X319 UNVERIFIED')
try
disp(true(2,2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X320 UNVERIFIED')
try
disp([1+2i; 3.5-4i])
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X321 UNVERIFIED')
try
disp(0.001 + 1i)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X322 UNVERIFIED')
try
disp(-1 - 1i)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X323 UNVERIFIED')
try
disp(single(2.5))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X324 UNVERIFIED')
try
format long
disp(-pi)
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X325 UNVERIFIED')
try
format long
disp([0.05 1])
format short
catch err
disp(['ERROR: ' err.message])
end
format short
disp('--- case X326 UNVERIFIED')
try
disp(ones(2,2,2))
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X327 UNVERIFIED')
try
disp([1 2; 3 4] * 0.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case X328 UNVERIFIED')
try
disp((1:13) + 0.5)
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y001 UNVERIFIED')
try
s = num2str([-1.5 2.5]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y002 UNVERIFIED')
try
s = num2str([1.5 -2.5]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y003 UNVERIFIED')
try
s = num2str(-0.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y004 UNVERIFIED')
try
s = num2str([10 -200]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y005 UNVERIFIED')
try
s = num2str([-1 -2]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y006 UNVERIFIED')
try
s = num2str([-10; 5]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y007 UNVERIFIED')
try
s = num2str([1 NaN -3]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y008 UNVERIFIED')
try
s = num2str([1.5 NaN]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y009 UNVERIFIED')
try
s = num2str([Inf -Inf]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y010 UNVERIFIED')
try
s = num2str(123456789); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y011 UNVERIFIED')
try
s = num2str(1.23456789e10); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y012 UNVERIFIED')
try
s = num2str(1e16); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y013 UNVERIFIED')
try
s = num2str(1e23); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y014 UNVERIFIED')
try
s = num2str(1e5+0.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y015 UNVERIFIED')
try
s = num2str(-0); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y016 UNVERIFIED')
try
s = num2str(1e-20); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y017 UNVERIFIED')
try
s = num2str(0.000123456789); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y018 UNVERIFIED')
try
s = num2str([0.001 1000]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y019 UNVERIFIED')
try
s = num2str([1 2; 3 4] * 0.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y020 UNVERIFIED')
try
s = num2str([1.5 1000.25; 3 4]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y021 UNVERIFIED')
try
s = num2str(int8([1 -2 3])); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y022 UNVERIFIED')
try
s = num2str(uint8([1 2; 30 4])); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y023 UNVERIFIED')
try
s = num2str(true(2)); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y024 UNVERIFIED')
try
s = num2str(single(0.1)); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y025 UNVERIFIED')
try
s = num2str(1+0.5i); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y026 UNVERIFIED')
try
s = num2str([1.5+2i 3-4.25i]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y027 UNVERIFIED')
try
s = num2str(complex(1, 0)); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y028 UNVERIFIED')
try
s = num2str(-1-1i); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y029 UNVERIFIED')
try
s = num2str(3, 5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y030 UNVERIFIED')
try
s = num2str(123.456, 2); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y031 UNVERIFIED')
try
s = num2str([pi; 100*pi], 4); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y032 UNVERIFIED')
try
s = num2str([1 2 3], 3); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y033 UNVERIFIED')
try
s = num2str(-pi, 3); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y034 UNVERIFIED')
try
s = num2str(pi, '%d'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y035 UNVERIFIED')
try
s = num2str([1 2 3], '%5.1f'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y036 UNVERIFIED')
try
s = num2str([1 2; 3 4], '%d'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y037 UNVERIFIED')
try
s = num2str(1e10, '%g'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y038 UNVERIFIED')
try
s = mat2str(single([1.5 2.5])); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y039 UNVERIFIED')
try
s = mat2str(int8(-5)); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y040 UNVERIFIED')
try
s = mat2str([1.5 NaN; Inf -Inf]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y041 UNVERIFIED')
try
s = mat2str(0.1+0.2); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y042 UNVERIFIED')
try
s = mat2str(pi, 20); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y043 UNVERIFIED')
try
s = mat2str([1+2i 3.5-4.25i; 5 6]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y044 UNVERIFIED')
try
s = mat2str(1e15); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y045 UNVERIFIED')
try
s = mat2str(1e16); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y046 UNVERIFIED')
try
s = mat2str(123456789.123456789); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y047 UNVERIFIED')
try
s = mat2str(-0); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y048 UNVERIFIED')
try
s = mat2str(zeros(2,0)); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y049 UNVERIFIED')
try
s = mat2str(true(0,0)); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y050 UNVERIFIED')
try
s = mat2str([0.1 1e-10]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y051 UNVERIFIED')
try
s = mat2str(100000.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y052 UNVERIFIED')
try
s = mat2str(uint8([1 2; 3 4])); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y053 UNVERIFIED')
try
s = mat2str(1:5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y054 UNVERIFIED')
try
s = mat2str([1 2 3]'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y055 UNVERIFIED')
try
s = mat2str(1i); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y056 UNVERIFIED')
try
s = int2str(2.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y057 UNVERIFIED')
try
s = int2str(-2.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y058 UNVERIFIED')
try
s = int2str(3.49); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y059 UNVERIFIED')
try
s = int2str(-0.4); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y060 UNVERIFIED')
try
s = int2str(1e10); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y061 UNVERIFIED')
try
s = int2str(123456789.6); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y062 UNVERIFIED')
try
s = int2str(NaN); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y063 UNVERIFIED')
try
s = int2str(Inf); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y064 UNVERIFIED')
try
s = int2str(-Inf); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y065 UNVERIFIED')
try
s = sprintf('%d,%d;', 1, 2, 3); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y066 UNVERIFIED')
try
s = sprintf('%s|%s|', 'a'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y067 UNVERIFIED')
try
s = sprintf('%d|%s|%d|', 1, 'ab'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y068 UNVERIFIED')
try
s = sprintf('<%d>', []); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y069 UNVERIFIED')
try
s = sprintf('<%s>', ''); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y070 UNVERIFIED')
try
s = sprintf('<%s>', [], []); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y071 UNVERIFIED')
try
s = sprintf('<%d>', [], 5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y072 UNVERIFIED')
try
s = sprintf('<%d>', 5, []); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y073 UNVERIFIED')
try
s = sprintf('<%s>', '', ''); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y074 UNVERIFIED')
try
s = sprintf('<%s,%d>', '', 5, 'x', 6); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y075 UNVERIFIED')
try
s = sprintf('<%5s>', '', 'ab'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y076 UNVERIFIED')
try
s = sprintf('<%-5s>', '', 'ab'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y077 UNVERIFIED')
try
s = sprintf('<%f>', 1, '', 2); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y078 UNVERIFIED')
try
s = sprintf('<%s>', zeros(1,0), 'a'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y079 UNVERIFIED')
try
s = sprintf('%d', 123456789012); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y080 UNVERIFIED')
try
s = sprintf('%d', 1e15); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y081 UNVERIFIED')
try
s = sprintf('%d', -0.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y082 UNVERIFIED')
try
s = sprintf('%i', 2.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y083 UNVERIFIED')
try
s = sprintf('%x', 255); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y084 UNVERIFIED')
try
s = sprintf('%x', 2.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y085 UNVERIFIED')
try
s = sprintf('%5.2d|', 7); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y086 UNVERIFIED')
try
s = sprintf('%g', 1e5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y087 UNVERIFIED')
try
s = sprintf('%g', 123456); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y088 UNVERIFIED')
try
s = sprintf('%g', 1234567); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y089 UNVERIFIED')
try
s = sprintf('%g', 0.0001234); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y090 UNVERIFIED')
try
s = sprintf('%g %g', NaN, -Inf); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y091 UNVERIFIED')
try
s = sprintf('%d %d', NaN, Inf); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y092 UNVERIFIED')
try
s = sprintf('%5.1f|%-8.3e|', pi, pi); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y093 UNVERIFIED')
try
s = sprintf('%s', 'abc', 100); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y094 UNVERIFIED')
try
s = sprintf('%s', 3.5); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y095 UNVERIFIED')
try
s = sprintf('%c%c%c', 72, 105, 33); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y096 UNVERIFIED')
try
s = sprintf('%d', true); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y097 UNVERIFIED')
try
s = sprintf('%d ', int8([1 -2 3])); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y098 UNVERIFIED')
try
s = sprintf('%d%%', 50); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y099 UNVERIFIED')
try
s = sprintf('%.3s|', 'abcdef'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y100 UNVERIFIED')
try
s = sprintf('%*d|', 5, 42); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y101 UNVERIFIED')
try
s = sprintf('%d %s;', 1, 'a', 2, 'b'); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y102 UNVERIFIED')
try
s = sprintf('%d', [1 2; 3 4]); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
disp('--- case Y103 UNVERIFIED')
try
s = sprintf('%d+%di ', 1+2i); for k = 1:max(rows(s), 1), printf('[%s]\n', s(k:min(k, rows(s)),:)); end
catch err
disp(['ERROR: ' err.message])
end
