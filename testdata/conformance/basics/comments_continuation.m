% percent comment
# hash comment
x = 1; % trailing percent comment
y = 2; # trailing hash comment
z = x + ...
    y;
printf("%d\n", z);
%{
block comment
printf("not printed\n");
%}
#{
another block
#}
m = [1 2 ...
     3 4];
printf("%d\n", numel(m));
s = 'a%b#c';
printf("%s\n", s);
t = "100% #1";
printf("%s\n", t);
if true, printf("one-line\n"); end
w = [1, 2, ... comment after continuation
     3];
printf("%d\n", sum(w));
printf("%d\n", 1 + ...
  2);
