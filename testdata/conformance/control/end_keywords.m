1;
% Octave-specific block terminators
function r = twice(x)
  r = 2 * x;
endfunction
x = 3;
if x > 2
  disp("endif form");
endif
k = 0;
while k < 2
  k++;
endwhile
printf("%d\n", k);
for j = 1:2
  printf("j=%d\n", j);
endfor
switch x
  case 3
    disp("endswitch form");
endswitch
try
  error("oops");
catch err
  disp(err.message);
end_try_catch
unwind_protect
  disp("protected");
unwind_protect_cleanup
  disp("cleanup");
end_unwind_protect
do
  k--;
until k <= 0
printf("%d\n", twice(k + 4));
