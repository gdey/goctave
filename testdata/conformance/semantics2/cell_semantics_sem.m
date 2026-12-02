% cell semantics: content display, deletion vs emptying, assignment forms
c = cell(2)
c(2) = {5}
c{3} = 'x'
d = {1, 2, 3};
d(2) = []
d = {1, 2, 3};
d{2} = []
d = {1, 2, 3};
d(2) = {[]}
try, d(2) = 5, catch err, disp(err.message); end
try, d{2} = {6}, catch err, disp(err.message); end
try, d(4) = {7}, catch err, disp(err.message); end
try, d(6) = [], catch err, disp(err.message); end
n = {1, {2, {3, {4}}}};
n{2}{2}{2}{1}
n{2}{1}
class(n{2}{2})
n{2}{2}{1} = 30;
n{2}{2}
iscellstr({'a', 'b'})
iscellstr({'a', 1})
iscellstr({})
iscellstr({'a'; ''})
iscellstr({{'a'}})
e = {};
e{end+1} = 1;
e{end+1} = 'two';
e(end+1) = {3};
e
numel(e)
f = {1, 2};
f = [f, {3}]
try, f = [f, 4], catch err, disp(err.message); end
f = [{0}, f]
f = [f; f];
size(f)
g = {};
g(3) = {1}
h = cell(1, 3);
h{2}(3) = 7
isempty(h{1})
k = {65, 'a'};
[k{:}]
k(:)'
k{:}
class(k(1))
class(k{1})
m = {1, 2; 3, 4};
m(:, 1)
m{2, 1}
m(1, :) = []
m{end}
p = {};
try, p{2}.x = 1, catch err, disp(err.message); end
try, p{1}, catch err, disp(err.message); end
q = {1, 2, 3};
q([1 3]) = {'a', 'b'}
try, q([1 3]) = {'z'}, catch err, disp(err.message); end
try, q([1 3]) = 'z', catch err, disp(err.message); end
try, q{[1 3]} = 0, catch err, disp(err.message); end
r = {@sin, @cos};
r{2}(0)
s = {[1 2 3]};
s{1}(2) = 20;
s{1}
t = cell(2, 2);
t{:}
isempty(t{1})
u = num2cell(1:3);
[u{:}] = deal(0);
u
cellfun(@isempty, {[], '', {}, 0, ' '})
printf("done\n");
