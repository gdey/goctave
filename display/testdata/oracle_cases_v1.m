% Oracle script for package display: run with a real GNU Octave,
%   octave --no-gui --norc --quiet oracle_cases.m > actual.txt
% and diff actual.txt against oracle_expected.txt.
% Cases marked UNVERIFIED were written without access to Octave.
% Generated from the test tables (GOCTAVE_WRITE_ORACLE=1 go test ./display/).
1;
format short
disp('--- case C001')
x = {1, 'a'}
disp('--- case C002')
x = {1, [1 2 3]; 'abc', 2.5}
disp('--- case C003')
x = {}
disp('--- case C004')
x = cell(1,0)
disp('--- case C005')
x = cell(0,3)
disp('--- case C006')
x = {{1}}
disp('--- case C007')
x = {[]}
disp('--- case C008')
x = cell(2,2)
disp('--- case C009')
x = {1+2i, true, pi}
disp('--- case C010')
x = {int8([1 2])}
disp('--- case C011')
x = {[1;2]}
disp('--- case C012')
x = {'abc'; 'de'}
disp('--- case C013')
x = {{}}
disp('--- case C014')
x = {zeros(0,3)}
disp('--- case C015')
x = {1.5, 'x', [1.5 2.5]}
disp('--- case C016')
x = {1, {2, {3}}}
disp('--- case C017')
x = {@sin}
disp('--- case C018 UNVERIFIED')
x = {''}
disp('--- case C019 UNVERIFIED')
x = {@(x) x + 1}
disp('--- case C020 UNVERIFIED')
x = {['ab';'cd']}
disp('--- case C021 UNVERIFIED')
x = cell(1,1,2)
disp('--- case C022 UNVERIFIED')
x = {struct('a', 1)}
disp('--- case C023')
x = struct('a', 1, 'b', 'hello', 'm', [1 2; 3 4])
disp('--- case C024')
x = struct('a', 1)
disp('--- case C025')
x = struct('a', 1, 't', struct('x', 2))
disp('--- case C026')
x = struct('c', {{1, 'a'}})
disp('--- case C027')
x = struct('a', {1, 2, 3}, 'b', 'z')
disp('--- case C028')
x = repmat(struct('a', 1), 2, 2)
disp('--- case C029 UNVERIFIED')
x = struct('e', [], 'z', 1+2i, 't', true, 'f', @sin, 's', '')
disp('--- case C030')
x = struct('v', [1.5; 2.5], 'k', int8([1 2 3]))
disp('--- case C031')
x = struct('p', pi, 'name', 'Bob', 'n', -3)
disp('--- case C032 UNVERIFIED')
x = struct()
disp('--- case C033 UNVERIFIED')
x = struct('a', {})
disp('--- case C034 UNVERIFIED')
x = struct('a', {}, 'b', {})
disp('--- case C035 UNVERIFIED')
x = repmat(struct(), 0, 0)
disp('--- case C036 UNVERIFIED')
x = struct('t', struct('a', {1, 2}))
disp('--- case C037 UNVERIFIED')
x = struct('f', @(x) x + 1)
disp('--- case C038 UNVERIFIED')
x = struct('c', {{}})
disp('--- case C039 UNVERIFIED')
x = struct('s', ['ab';'cd'])
disp('--- case P001')
disp(5)
disp('--- case P002')
disp(pi)
disp('--- case P003')
disp(-0.5)
disp('--- case P004')
disp(-7)
disp('--- case P005')
disp(0)
disp('--- case P006')
disp(100000)
disp('--- case P007')
disp(0.1)
disp('--- case P008')
disp(1e-5)
disp('--- case P009')
disp(123456.789)
disp('--- case P010')
disp(NaN)
disp('--- case P011')
disp(Inf)
disp('--- case P012')
disp(-Inf)
disp('--- case P013')
format long
disp(pi)
format short
disp('--- case P014')
disp(single(pi))
disp('--- case P015')
disp('hello')
disp('--- case P016')
disp('a b c')
disp('--- case P017')
disp('')
disp('--- case P018')
disp("dq")
disp('--- case P019')
disp(['abc';'def'])
disp('--- case P020')
disp([1 2 3])
disp('--- case P021')
disp([1.5 2.5])
disp('--- case P022')
disp([1 2;3 4])
disp('--- case P023')
disp([1;2;3])
disp('--- case P024')
disp(magic(3))
disp('--- case P025')
disp([0.001 1000])
disp('--- case P026')
disp([NaN 1 Inf])
disp('--- case P027')
format long
disp([pi; exp(1)])
format short
disp('--- case P028')
disp(true)
disp('--- case P029')
disp([true false])
disp('--- case P030')
disp(logical(eye(2)))
disp('--- case P031')
disp(3+4i)
disp('--- case P032')
disp(1.5+2.5i)
disp('--- case P033')
disp([1+2i 3-4i])
disp('--- case P034')
disp(int8(5))
disp('--- case P035')
disp(uint8(200))
disp('--- case P036')
disp(int8([1 2 3]))
disp('--- case P037')
disp(int32([-5 10]))
disp('--- case P038')
disp({1})
disp('--- case P039')
disp({1, 'a'; [1 2], {2}})
disp('--- case P040')
disp(@sin)
disp('--- case P041')
disp(@(x) x + 1)
disp('--- case P042 UNVERIFIED')
disp(1e10)
disp('--- case P043 UNVERIFIED')
disp([])
disp('--- case P044 UNVERIFIED')
disp(zeros(0,3))
disp('--- case P045 UNVERIFIED')
disp({})
disp('--- case P046 UNVERIFIED')
disp(struct('a', 1, 'b', 'hello'))
disp('--- case P047 UNVERIFIED')
disp(struct('a', {1, 2, 3}))
disp('--- case P048 UNVERIFIED')
disp([1:20] + 0)
disp('--- case P049 UNVERIFIED')
disp(zeros(1,2,2))
disp('--- case S001')
x = 5
disp('--- case S002')
x = pi
disp('--- case S003')
x = -0.5
disp('--- case S004')
x = 1e-5
disp('--- case S005')
x = 1e5
disp('--- case S006')
x = 123456.789
disp('--- case S007')
x = pi*1e5
disp('--- case S008')
x = 0.1
disp('--- case S009')
x = 0.5
disp('--- case S010')
x = 1.5
disp('--- case S011')
x = 10.5
disp('--- case S012')
x = 100.5
disp('--- case S013')
x = 1234.5
disp('--- case S014')
x = 12345.678
disp('--- case S015')
x = -123.456
disp('--- case S016')
x = 1/3
disp('--- case S017')
x = 0.001
disp('--- case S018')
x = 2.5e-3
disp('--- case S019')
x = 1e-20
disp('--- case S020')
x = Inf
disp('--- case S021')
x = -Inf
disp('--- case S022')
x = NaN
disp('--- case S023')
x = 0
disp('--- case S024')
x = -7
disp('--- case S025')
x = 99999
disp('--- case S026')
x = 1e5+0.5
disp('--- case S027')
x = 1e100
disp('--- case S028')
x = -1.5e-7
disp('--- case S029')
x = true
disp('--- case S030')
x = false
disp('--- case S031 UNVERIFIED')
x = 0.05
disp('--- case S032 UNVERIFIED')
x = 0.012345
disp('--- case S033 UNVERIFIED')
x = 1e10
disp('--- case S034 UNVERIFIED')
x = 1e15
disp('--- case S035 UNVERIFIED')
x = 2^53
disp('--- case S036 UNVERIFIED')
x = 1e19
disp('--- case S037 UNVERIFIED')
x = 123456789
disp('--- case S038 UNVERIFIED')
x = -0
disp('--- case S039 UNVERIFIED')
x = 9.99999
disp('--- case S040 UNVERIFIED')
x = 0.99999
disp('--- case S041')
format long
x = pi
format short
disp('--- case S042')
format long
x = exp(1)
format short
disp('--- case S043')
format long
x = sqrt(2)
format short
disp('--- case S044')
format long
x = 5
format short
disp('--- case S045 UNVERIFIED')
format long
x = 1e10
format short
disp('--- case S046')
format long
x = 0.1
format short
disp('--- case S047')
format long
x = -0.5
format short
disp('--- case S048 UNVERIFIED')
format long
x = 1/3
format short
disp('--- case S049 UNVERIFIED')
format long
x = 1e-5
format short
disp('--- case S050 UNVERIFIED')
format long
x = 100.5
format short
disp('--- case S051 UNVERIFIED')
format long
x = pi*1e5
format short
disp('--- case S052 UNVERIFIED')
format long
x = 123456.789
format short
disp('--- case S053 UNVERIFIED')
format long
x = 0.05
format short
disp('--- case S054')
format long
x = single(pi)
format short
disp('--- case S055')
x = single(pi)
disp('--- case S056 UNVERIFIED')
format long
x = single(0.1)
format short
disp('--- case S057 UNVERIFIED')
format long
x = single(100.5)
format short
disp('--- case S058')
x = single(5)
disp('--- case S059')
x = int8(5)
disp('--- case S060')
x = int32(-42)
disp('--- case S061')
x = uint8(255)
disp('--- case S062')
x = intmax('int64')
disp('--- case S063')
x = intmax('uint64')
disp('--- case S064')
x = intmin('int64')
disp('--- case S065')
format long
x = int8(5)
format short
disp('--- case S066')
x = 3 + 4i
disp('--- case S067')
x = 0.5 - 1.25i
disp('--- case S068')
x = 1.5 + 2i
disp('--- case S069')
x = -1 - 1i
disp('--- case S070')
x = 1i
disp('--- case S071')
x = sqrt(-2)
disp('--- case S072')
x = exp(i*pi)
disp('--- case S073')
format long
x = 1.5 + 2.5i
format short
disp('--- case S074 UNVERIFIED')
x = complex(NaN, 1)
disp('--- case S075 UNVERIFIED')
x = complex(1, Inf)
disp('--- case S076 UNVERIFIED')
x = complex(1, -Inf)
disp('--- case S077 UNVERIFIED')
x = 100.5 + 0.25i
disp('--- case S078 UNVERIFIED')
x = 12.5 - 3.25i
disp('--- case S079 UNVERIFIED')
x = 1e10 + 1i
disp('--- case S080 UNVERIFIED')
x = 0.001 + 1i
disp('--- case S081')
x = 'hello'
disp('--- case S082')
x = 'abc'
disp('--- case S083')
x = "a b"
disp('--- case S084')
x = ''
disp('--- case S085')
x = ['abc';'def']
disp('--- case S086 UNVERIFIED')
x = char(zeros(0,3))
disp('--- case S087 UNVERIFIED')
x = char(zeros(1,0))
disp('--- case S088')
x = @sin
disp('--- case S089')
x = @(x) x .^ 2 + 1
disp('--- case S090')
x = @() 42
disp('--- case M001')
x = [1 2 3]
disp('--- case M002')
x = [1.5 2.5]
disp('--- case M003')
x = [1 1000000]
disp('--- case M004')
x = [NaN 1 Inf]
disp('--- case M005')
x = [1;2;3]
disp('--- case M006')
x = 1:5
disp('--- case M007')
x = [1 2;3 4]
disp('--- case M008')
x = magic(4)
disp('--- case M009')
x = [-1 2]
disp('--- case M010')
x = [-1.5 2.5]
disp('--- case M011')
x = [10 200;3000 4]
disp('--- case M012')
x = [0.1 0.22 0.333]
disp('--- case M013')
x = [1.5 10.5 100.5]
disp('--- case M014')
x = [99999 100000]
disp('--- case M015')
x = [1.5; -2.25]
disp('--- case M016')
x = [0 0.5]
disp('--- case M017')
x = [1.5 NaN]
disp('--- case M018')
x = [Inf -Inf]
disp('--- case M019')
x = [NaN NaN]
disp('--- case M020')
x = [1e5 1e-5]
disp('--- case M021')
x = [0.001 1000]
disp('--- case M022')
x = eye(2)
disp('--- case M023')
x = [0.5 0.25; 0.125 1]
disp('--- case M024')
x = [1 -1; -1 1]
disp('--- case M025')
x = [100 -200 300]
disp('--- case M026')
x = [pi; exp(1)]
disp('--- case M027')
x = [1000.5 2000.5]
disp('--- case M028')
x = [10.5 20.25]
disp('--- case M029 UNVERIFIED')
x = [1e-3 1]
disp('--- case M030 UNVERIFIED')
x = [0.01 1]
disp('--- case M031 UNVERIFIED')
x = [0.05 0.5]
disp('--- case M032 UNVERIFIED')
x = [1000.5 2]
disp('--- case M033 UNVERIFIED')
x = [100.5 2]
disp('--- case M034 UNVERIFIED')
x = [12345.5 1.5]
disp('--- case M035 UNVERIFIED')
x = [0.001 0.002]
disp('--- case M036 UNVERIFIED')
x = [0 1e-5]
disp('--- case M037 UNVERIFIED')
x = [1e100 1.5]
disp('--- case M038 UNVERIFIED')
x = [1e10 1]
disp('--- case M039 UNVERIFIED')
x = [1e19 1]
disp('--- case M040 UNVERIFIED')
x = [0 -0]
disp('--- case M041 UNVERIFIED')
x = [NaN 1.5 -Inf]
disp('--- case M042 UNVERIFIED')
x = [NaN -1000]
disp('--- case M043 UNVERIFIED')
x = [0 100.5]
disp('--- case M044 UNVERIFIED')
x = [0 0.001 1]
disp('--- case M045 UNVERIFIED')
x = [0 0.01]
disp('--- case M046')
x = []
disp('--- case M047')
x = zeros(2,0)
disp('--- case M048')
x = zeros(0,3)
disp('--- case M049')
x = 1:0
disp('--- case M050')
x = zeros(0,3,2)
disp('--- case M051')
x = int8(zeros(0,3))
disp('--- case M052')
x = true(0,0)
disp('--- case M053 UNVERIFIED')
x = 1:20
disp('--- case M054')
x = [1:20] + 0
disp('--- case M055')
x = [0.1:0.1:1; 1.1:0.1:2]
disp('--- case M056')
x = [100:113] + 0
disp('--- case M057')
x = (1:13) + 0.5
disp('--- case M058 UNVERIFIED')
x = ones(1,20)
disp('--- case M059 UNVERIFIED')
x = ones(1,21)
disp('--- case M062 UNVERIFIED')
x = int8(1:30)
disp('--- case M063 UNVERIFIED')
x = zeros(2,2,2)
disp('--- case M064 UNVERIFIED')
x = reshape(1:8, 2, 2, 2) / 2
disp('--- case M065 UNVERIFIED')
x = ones(1,2,1,2)
disp('--- case M066')
format long
x = [1 2 3]
format short
disp('--- case M067')
format long
x = [1.5 2.5]
format short
disp('--- case M068')
format long
x = [pi; exp(1)]
format short
disp('--- case M069')
format long
x = [1e-5 1]
format short
disp('--- case M070 UNVERIFIED')
format long
x = pi*ones(1,5)
format short
disp('--- case M071')
format long
x = single([1.5 2.5])
format short
disp('--- case M072')
x = single([1.5 2.5])
disp('--- case M073 UNVERIFIED')
format long
x = [10.5 2.25]
format short
disp('--- case M074')
x = [1+2i, 3-4i]
disp('--- case M075')
x = [1+2i, 3.5-1i]
disp('--- case M076')
x = [1+2i; 3-4i]
disp('--- case M077')
x = [-1.5+0.5i, 2.25-0.75i]
disp('--- case M078 UNVERIFIED')
x = [10+2i, 3-40i]
disp('--- case M079 UNVERIFIED')
x = [1.5, 2i]
disp('--- case M080 UNVERIFIED')
x = [-1-1i, 1+1i]
disp('--- case M081 UNVERIFIED')
format long
x = [1+2i, 3.5-1i]
format short
disp('--- case M082 UNVERIFIED')
x = [0.001+1i, 2]
disp('--- case M083 UNVERIFIED')
x = [0.001+1i, 2+2i]
disp('--- case M084')
x = int8([1 2 3])
disp('--- case M085')
x = int32([-1 20 300])
disp('--- case M086')
x = int32([10; -200])
disp('--- case M087')
x = uint8([255 0])
disp('--- case M088')
x = int16([1 2; 3 4])
disp('--- case M089')
x = uint16([100 2; 3 40])
disp('--- case M090')
x = int8([-1 -2])
disp('--- case M091')
x = [true false true]
disp('--- case M092')
x = logical(eye(2))
disp('--- case M093')
x = [true; false]
disp('--- case M094')
format long
x = int8([1 2 3])
format short
disp('--- case N001')
disp(num2str(42))
disp('--- case N002')
disp(num2str(pi))
disp('--- case N003')
disp(num2str(123.456))
disp('--- case N004')
disp(num2str(1e10))
disp('--- case N005')
disp(num2str(0.1+0.2))
disp('--- case N006')
disp(num2str([1 2 3]))
disp('--- case N007')
disp(num2str(-5))
disp('--- case N008')
disp(num2str(0))
disp('--- case N009')
disp(num2str(1.5))
disp('--- case N010')
disp(num2str(0.5))
disp('--- case N011')
disp(num2str(0.1))
disp('--- case N012')
disp(num2str(-pi))
disp('--- case N013')
disp(num2str(100))
disp('--- case N014')
disp(num2str(1e5))
disp('--- case N015')
disp(num2str(12345.6789))
disp('--- case N016')
disp(num2str(123456.789))
disp('--- case N017')
disp(num2str(99999.5))
disp('--- case N018')
disp(num2str(1e-5))
disp('--- case N019')
disp(num2str(pi, 8))
disp('--- case N020')
disp(num2str(pi, 4))
disp('--- case N021')
disp(num2str(pi, 10))
disp('--- case N022')
disp(num2str(1.23456789, 4))
disp('--- case N023')
disp(num2str(1234.5678, 2))
disp('--- case N024')
disp(num2str('hello'))
disp('--- case N025')
disp(num2str(true))
disp('--- case N026')
disp(num2str(1+2i))
disp('--- case N027')
disp(num2str(3-4i))
disp('--- case N028')
disp(num2str(NaN))
disp('--- case N029')
disp(num2str(Inf))
disp('--- case N030')
disp(num2str(-Inf))
disp('--- case N031')
disp(num2str([1 2; 3 4]))
disp('--- case N032')
disp(num2str(int8(5)))
disp('--- case N033')
disp(num2str(uint8(200)))
disp('--- case N034')
disp(num2str(single(pi)))
disp('--- case N035')
disp(num2str([]))
disp('--- case N036')
disp(num2str(2^53))
disp('--- case N037')
disp(num2str(42, '%d apples'))
disp('--- case N038')
disp(num2str(pi, '%.2f'))
disp('--- case N039')
disp(num2str(['ab';'cd']))
disp('--- case N040 UNVERIFIED')
disp(num2str([10 200; 3 4]))
disp('--- case N041 UNVERIFIED')
disp(num2str([-1 2]))
disp('--- case N042 UNVERIFIED')
disp(num2str([1.5 2.5]))
disp('--- case N043 UNVERIFIED')
disp(num2str([true false]))
disp('--- case N044 UNVERIFIED')
disp(num2str([1 NaN]))
disp('--- case N045 UNVERIFIED')
disp(num2str([pi exp(1)], 3))
disp('--- case N046 UNVERIFIED')
disp(num2str([pi; exp(1)]))
disp('--- case N047 UNVERIFIED')
disp(num2str(1.23456789e-3))
disp('--- case N048 UNVERIFIED')
disp(num2str(123456789.123))
disp('--- case N049 UNVERIFIED')
disp(num2str(1e15))
disp('--- case N050 UNVERIFIED')
disp(num2str(1e-10))
disp('--- case N051 UNVERIFIED')
disp(num2str(1.5-2.5i))
disp('--- case N052 UNVERIFIED')
disp(num2str([1+2i 3-4i]))
disp('--- case N053 UNVERIFIED')
disp(num2str(pi, '%10.5f'))
disp('--- case N054 UNVERIFIED')
disp(num2str([1 2 3], '%d,'))
disp('--- case N055 UNVERIFIED')
disp(num2str([1 2; 3 4], '%d '))
disp('--- case T001')
disp(mat2str([1 2;3 4]))
disp('--- case T002')
disp(mat2str(5))
disp('--- case T003')
disp(mat2str(pi))
disp('--- case T004')
disp(mat2str([1.5 2.5]))
disp('--- case T005')
disp(mat2str([1;2;3]))
disp('--- case T006')
disp(mat2str(true))
disp('--- case T007')
disp(mat2str([true false]))
disp('--- case T008')
disp(mat2str(logical(eye(2))))
disp('--- case T009')
disp(mat2str('abc'))
disp('--- case T010')
disp(mat2str(1+2i))
disp('--- case T011')
disp(mat2str([1+2i 3-4i]))
disp('--- case T012')
disp(mat2str(1.5-2.5i))
disp('--- case T013')
disp(mat2str([]))
disp('--- case T014')
disp(mat2str(zeros(0,3)))
disp('--- case T015')
disp(mat2str(pi, 4))
disp('--- case T016')
disp(mat2str([pi exp(1)], 3))
disp('--- case T017')
disp(mat2str(-0.5))
disp('--- case T018')
disp(mat2str(0.1))
disp('--- case T019')
disp(mat2str(1/3))
disp('--- case T020')
disp(mat2str(Inf))
disp('--- case T021')
disp(mat2str([NaN -Inf]))
disp('--- case T022')
disp(mat2str(1e10))
disp('--- case T023')
disp(mat2str(1e-5))
disp('--- case T024')
disp(mat2str(1e20))
disp('--- case T025')
disp(mat2str(123456789012))
disp('--- case T026')
disp(mat2str([0.1 0.2; 0.3 0.4]))
disp('--- case T027')
disp(mat2str(int8([1 2])))
disp('--- case T028')
disp(mat2str(int16(5)))
disp('--- case T029')
disp(mat2str(uint8([1;2])))
disp('--- case T030 UNVERIFIED')
disp(mat2str(single(pi)))
disp('--- case T031 UNVERIFIED')
disp(mat2str(['ab';'cd']))
disp('--- case T032 UNVERIFIED')
disp(mat2str(''))
disp('--- case T033 UNVERIFIED')
disp(mat2str(complex(1, NaN)))
disp('--- case T034 UNVERIFIED')
disp(mat2str(complex(1, -Inf)))
disp('--- case F001')
printf('[%s]\n', sprintf('%d', 5));
disp('--- case F002')
printf('[%s]\n', sprintf('%i', 42));
disp('--- case F003')
printf('[%s]\n', sprintf('%d,', [1 2 3]));
disp('--- case F004')
printf('[%s]\n', sprintf('%d and %d', 1));
disp('--- case F005')
printf('[%s]\n', sprintf('hello'));
disp('--- case F006')
printf('[%s]\n', sprintf('%d'));
disp('--- case F007')
printf('[%s]\n', sprintf('%d\n'));
disp('--- case F008')
printf('[%s]\n', sprintf('a%db%sc'));
disp('--- case F009')
printf('[%s]\n', sprintf('%f', pi));
disp('--- case F010')
printf('[%s]\n', sprintf('%.2f', pi));
disp('--- case F011')
printf('[%s]\n', sprintf('%10.4f|', pi));
disp('--- case F012')
printf('[%s]\n', sprintf('%-10.4f|', pi));
disp('--- case F013')
printf('[%s]\n', sprintf('%08.3f', pi));
disp('--- case F014')
printf('[%s]\n', sprintf('%e', 12345.678));
disp('--- case F015')
printf('[%s]\n', sprintf('%E', 0.000123));
disp('--- case F016')
printf('[%s]\n', sprintf('%+.2e', 12345));
disp('--- case F017')
printf('[%s]\n', sprintf('%e', 0));
disp('--- case F018')
printf('[%s]\n', sprintf('%g', 0.0001));
disp('--- case F019')
printf('[%s]\n', sprintf('%g', 0.00001));
disp('--- case F020')
printf('[%s]\n', sprintf('%g', 100000));
disp('--- case F021')
printf('[%s]\n', sprintf('%g', 1e6));
disp('--- case F022')
printf('[%s]\n', sprintf('%g', pi));
disp('--- case F023')
printf('[%s]\n', sprintf('%g', 1.5));
disp('--- case F024')
printf('[%s]\n', sprintf('%g', 0));
disp('--- case F025')
printf('[%s]\n', sprintf('%g', 123456789));
disp('--- case F026')
printf('[%s]\n', sprintf('%G', 1e-10));
disp('--- case F027')
printf('[%s]\n', sprintf('%.10g', pi));
disp('--- case F028')
printf('[%s]\n', sprintf('%.3g', 1234.5));
disp('--- case F029')
printf('[%s]\n', sprintf('%#.3g', 1));
disp('--- case F030')
printf('[%s]\n', sprintf('%f', 1e10));
disp('--- case F031')
printf('[%s]\n', sprintf('%.0f', 2.5));
disp('--- case F032')
printf('[%s]\n', sprintf('%.0f', 3.5));
disp('--- case F033')
printf('[%s]\n', sprintf('%5d|', 42));
disp('--- case F034')
printf('[%s]\n', sprintf('%-5d|', 42));
disp('--- case F035')
printf('[%s]\n', sprintf('%05d', 42));
disp('--- case F036')
printf('[%s]\n', sprintf('%+d', 5));
disp('--- case F037')
printf('[%s]\n', sprintf('%+d', -5));
disp('--- case F038')
printf('[%s]\n', sprintf('% d', 5));
disp('--- case F039')
printf('[%s]\n', sprintf('%.3d', 5));
disp('--- case F040')
printf('[%s]\n', sprintf('%d', 0));
disp('--- case F041')
printf('[%s]\n', sprintf('%d', -17));
disp('--- case F042')
printf('[%s]\n', sprintf('%x', 255));
disp('--- case F043')
printf('[%s]\n', sprintf('%X', 255));
disp('--- case F044')
printf('[%s]\n', sprintf('%o', 8));
disp('--- case F045')
printf('[%s]\n', sprintf('%#x', 255));
disp('--- case F046')
printf('[%s]\n', sprintf('%#o', 8));
disp('--- case F047')
printf('[%s]\n', sprintf('%u', 42));
disp('--- case F048')
printf('[%s]\n', sprintf('%ld', 5));
disp('--- case F049')
printf('[%s]\n', sprintf('%lu', 7));
disp('--- case F050')
printf('[%s]\n', sprintf('%hd', 3));
disp('--- case F051')
printf('[%s]\n', sprintf('%lf', 1.5));
disp('--- case F052')
printf('[%s]\n', sprintf('%c', 65));
disp('--- case F053')
printf('[%s]\n', sprintf('%c%c%c', 'abc'));
disp('--- case F054')
printf('[%s]\n', sprintf('%c', 'hello'));
disp('--- case F055')
printf('[%s]\n', sprintf('%5c|', 'a'));
disp('--- case F056')
printf('[%s]\n', sprintf('%s', 'hello'));
disp('--- case F057')
printf('[%s]\n', sprintf('%10s|', 'abc'));
disp('--- case F058')
printf('[%s]\n', sprintf('%-10s|', 'abc'));
disp('--- case F059')
printf('[%s]\n', sprintf('%.2s', 'hello'));
disp('--- case F060')
printf('[%s]\n', sprintf('%s', 65));
disp('--- case F061')
printf('[%s]\n', sprintf('%s', [72 105]));
disp('--- case F062')
printf('[%s]\n', sprintf('%s', pi));
disp('--- case F063')
printf('[%s]\n', sprintf('%s', 1.5));
disp('--- case F064')
printf('[%s]\n', sprintf('%s|', 'abc', 'de'));
disp('--- case F065')
printf('[%s]\n', sprintf('%s', 'abc', 'def'));
disp('--- case F066')
printf('[%s]\n', sprintf('%s', '50%'));
disp('--- case F067')
printf('[%s]\n', sprintf('%s %d', 'abc', 5));
disp('--- case F068')
printf('[%s]\n', sprintf('%d %s', 1, 'abc'));
disp('--- case F069')
printf('[%s]\n', sprintf('%s-%s', 'ab', 65));
disp('--- case F070')
printf('[%s]\n', sprintf('%d', 'a'));
disp('--- case F071')
printf('[%s]\n', sprintf('%d ', 'abc'));
disp('--- case F072')
printf('[%s]\n', sprintf('%d', 1.5));
disp('--- case F073')
printf('[%s]\n', sprintf('%d', pi));
disp('--- case F074')
printf('[%s]\n', sprintf('%i', 0.1));
disp('--- case F075')
printf('[%s]\n', sprintf('%d', -2.5));
disp('--- case F076')
printf('[%s]\n', sprintf('%d', 1e10));
disp('--- case F077')
printf('[%s]\n', sprintf('%d', 2^53));
disp('--- case F078')
printf('[%s]\n', sprintf('%d', Inf));
disp('--- case F079')
printf('[%s]\n', sprintf('%d', -Inf));
disp('--- case F080')
printf('[%s]\n', sprintf('%d', NaN));
disp('--- case F081')
printf('[%s]\n', sprintf('%f', NaN));
disp('--- case F082')
printf('[%s]\n', sprintf('%f', Inf));
disp('--- case F083')
printf('[%s]\n', sprintf('%f', -Inf));
disp('--- case F084')
printf('[%s]\n', sprintf('%g', NaN));
disp('--- case F085')
printf('[%s]\n', sprintf('%e', Inf));
disp('--- case F086')
printf('[%s]\n', sprintf('%5d|', NaN));
disp('--- case F087')
printf('[%s]\n', sprintf('%-5d|', Inf));
disp('--- case F088')
printf('[%s]\n', sprintf('%5.1f|', Inf));
disp('--- case F089')
printf('[%s]\n', sprintf('%x', NaN));
disp('--- case F090')
printf('[%s]\n', sprintf('%d %s\n', 1, 'abc', 2, 'de'));
disp('--- case F091')
printf('[%s]\n', sprintf('%s=%d;', 'a', 1, 'bc', 2));
disp('--- case F092')
printf('[%s]\n', sprintf('%d,%d;', [1 2;3 4]));
disp('--- case F093')
printf('[%s]\n', sprintf('%5.2f %5.2f\n', [1.5 2.5; 3.5 4.5]));
disp('--- case F094')
printf('[%s]\n', sprintf('%d: %s\n', 1, 'one'));
disp('--- case F095')
printf('[%s]\n', sprintf('%d-%d ', 1, 2, 3, 4));
disp('--- case F096')
printf('[%s]\n', sprintf('%d', []));
disp('--- case F097')
printf('[%s]\n', sprintf('a%db', []));
disp('--- case F098')
printf('[%s]\n', sprintf('%s', ''));
disp('--- case F099')
printf('[%s]\n', sprintf('[%s]', ''));
disp('--- case F100')
printf('[%s]\n', sprintf('%d', true));
disp('--- case F101')
printf('[%s]\n', sprintf('%d %d', [true false]));
disp('--- case F102')
printf('[%s]\n', sprintf('%d', int8(5)));
disp('--- case F103')
printf('[%s]\n', sprintf('%d', uint8(200)));
disp('--- case F104')
printf('[%s]\n', sprintf('%f', single(1.5)));
disp('--- case F105')
printf('[%s]\n', sprintf('%f %f', 1+2i));
disp('--- case F106')
printf('[%s]\n', sprintf('%d,', [1+2i 3-4i]));
disp('--- case F107')
printf('[%s]\n', sprintf('%*d', 5, 42));
disp('--- case F108')
printf('[%s]\n', sprintf('%-*d|', 5, 42));
disp('--- case F109')
printf('[%s]\n', sprintf('%.*f', 2, pi));
disp('--- case F110')
printf('[%s]\n', sprintf('%*.*f', 8, 3, pi));
disp('--- case F111')
printf('[%s]\n', sprintf('%%'));
disp('--- case F112')
printf('[%s]\n', sprintf('100%%'));
disp('--- case F113')
printf('[%s]\n', sprintf('%d%%', 50));
disp('--- case F114')
printf('[%s]\n', sprintf('a\tb'));
disp('--- case F115')
printf('[%s]\n', sprintf('a\\b'));
disp('--- case F116')
printf('[%s]\n', sprintf('a\nb'));
disp('--- case F117')
printf('[%s]\n', sprintf('\x41\x42'));
disp('--- case F118')
printf('[%s]\n', sprintf('\101'));
disp('--- case F119')
printf('[%s]\n', sprintf('\"q\"'));
disp('--- case F120')
printf('[%s]\n', sprintf('x\ry'));
disp('--- case F121')
printf('[%s]\n', sprintf('%d\t%d\n', 1, 2));
disp('--- case F123 UNVERIFIED')
printf('[%s]\n', sprintf('%d %d\n', 1, 2, 3));
disp('--- case F124 UNVERIFIED')
printf('[%s]\n', sprintf('%d\n', []));
disp('--- case F125 UNVERIFIED')
printf('[%s]\n', sprintf('%d[%s]', 1, ''));
disp('--- case F126 UNVERIFIED')
printf('[%s]\n', sprintf('%s|%s|', 'a', '', 'b'));
disp('--- case F127 UNVERIFIED')
printf('[%s]\n', sprintf('abc', 1, 2));
disp('--- case F128 UNVERIFIED')
printf('[%s]\n', sprintf('%d', 1e20));
disp('--- case F129 UNVERIFIED')
printf('[%s]\n', sprintf('%d', 1e10+0.5));
disp('--- case F130 UNVERIFIED')
printf('[%s]\n', sprintf('%d', 1e-5));
disp('--- case F131 UNVERIFIED')
printf('[%s]\n', sprintf('%d', 1.23456789));
disp('--- case F132 UNVERIFIED')
printf('[%s]\n', sprintf('%x', 1.5));
disp('--- case F133 UNVERIFIED')
printf('[%s]\n', sprintf('%x', -1));
disp('--- case F134 UNVERIFIED')
printf('[%s]\n', sprintf('%u', -1));
disp('--- case F135 UNVERIFIED')
printf('[%s]\n', sprintf('%5d|', 1.5));
disp('--- case F136 UNVERIFIED')
printf('[%s]\n', sprintf('%c', 1.5));
disp('--- case F137 UNVERIFIED')
printf('[%s]\n', sprintf('%s', -1));
disp('--- case F138 UNVERIFIED')
printf('[%s]\n', sprintf('%5s|', 65));
disp('--- case F139 UNVERIFIED')
printf('[%s]\n', sprintf('%d%s', 'abc'));
disp('--- case F140 UNVERIFIED')
printf('[%s]\n', sprintf('%+d', Inf));
disp('--- case F141 UNVERIFIED')
printf('[%s]\n', sprintf('%05d', NaN));
