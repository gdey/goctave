   %   Unusual but legal formatting.
x=[1,2,3];y=x';z=x*y;
a = [ 1 , 2 , ...
      3 , 4 ] ;   b = a' ;
m = [1 -1
     +2 3
     4 - 5 6];
if x(1)==1,disp('one'),elseif x(1)==2,disp('two'),else,disp('other'),end
long_sum = 1 + 2 + ...  first part
           3 + 4 + ...  second part
           5;
f = @(t) ...
    t.^2 + ...
    1;
c = { 'a' , ...
      'b' ; ...
      'c' , 'd' };
w = [x' y];   v = [x', y] ;   u = [x ', '];
t = x';;; s = 'a';
q = f( 1 , ...
       2 );
r = max( [1 2
          3 4] ( : ) );
k = {@(p) p+1, @(p) p -1, @sin};
n = 1:3;	n2 = n(end:-1:1);
function	r=tight(a,b),r=a+b;end
function [ a , b ] = loose ( x , y )
a = x ; b = y ;
end
