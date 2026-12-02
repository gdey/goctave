% comment and continuation forms
x = 1; % percent comment
y = 2; # hash comment
z = x + ... continuation with trailing text
    y
%{
block comment
x = 100;
%}
x
#{
hash block comment
y = 200;
#}
y
a = [1 2 ... inside brackets
     3 4]
b = [1 2
     3 4]
c = [1, 2, ...
     3, 4]
d = {1, ...
     'two'}
s = 'percent % inside string'
t = "hash # inside string"
u = 'dots ... inside string'
if x == 1 % comment after condition
  disp('if ok');
end % comment after end
for k = 1:2 # comment after for header
end # comment after end
k
function_like = 3; %% double percent
function_like
m = [1 2 % comment inside matrix
     3 4]
n = [1 2 # hash inside matrix
     3 4];
n
v = 1 + ...
    2 + ...
    3
w = 'a'; % 'quoted' text in comment
w
   % indented comment
	% tab-indented comment
q = 5 ; %{ not a block
q
r = 6
printf("done\n");
