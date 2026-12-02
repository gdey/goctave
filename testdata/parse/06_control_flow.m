% Every control-flow construct in both end styles.
total = 0;
for i = 1:10
  if mod(i, 2) == 0
    continue;
  elseif i > 7
    break;
  else
    total += i;
  end
end

k = 0;
while true
  k++;
  if k >= 5, break; end
endwhile

do
  k--;
until k <= 0

switch total
  case 0
    msg = 'none';
  case {1, 4, 9, 16}
    msg = 'square';
  otherwise
    msg = sprintf('%d', total);
endswitch

switch lower(msg)
  case 'none', code = 0;
  case {'square', 'cube'}, code = 1;
  otherwise, code = -1;
end

for (j = 1:3) disp(j); endfor
for v = [1 2; 3 4], disp(v'); end
for c = {'a', 'b'}
  printf('%s\n', c{1});
end
if total, disp('nonzero'), end
if (total > 3) disp('big'); else disp('small'); endif
while k < 3 k += 1; end
x = 3; y = x++; x--; ++x; --x;
try
  error('MyPkg:myid', 'custom %d', 42);
catch err
  disp(err.identifier);
  disp(err.message);
end_try_catch
try, undefined_function_xyz(1); catch, disp(lasterr()); end
unwind_protect
  fid = 3;
  error('boom');
unwind_protect_cleanup
  disp('cleanup runs');
end_unwind_protect
