%{
This whole block is a comment.
x = this is not code
%{
  nested block
%}
still a comment
%}
x = 1;
#{
hash style block
#}
y = 2; %{ this is a line comment, not a block
z = 3;
  %{
  indented block comment
  %}
w = x + y + z; % trailing
# comment with 'quotes' and "double quotes" and ... dots
s = 'a % inside a string'; t = "a # inside a string";
u = [1 2 % comment inside a matrix
     3 4];
#! not a shebang here, just a comment
v = u'; % transpose then comment: it's fine
