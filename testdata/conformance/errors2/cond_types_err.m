% conditions of unusual types in if and while
if [], disp('empty true'); else, disp('empty false'); end
if 'a', disp('str true'); else, disp('str false'); end
if '', disp('estr true'); else, disp('estr false'); end
if "false", disp('false-str true'); else, disp('false-str false'); end
if [1 1 0], disp('vec true'); else, disp('vec false'); end
if [1 2; 3 4], disp('mat true'); else, disp('mat false'); end
try
  if {}, disp('cell true'); else, disp('cell false'); end
catch err
  disp(err.message);
end
try
  if {1}, disp('cell1 true'); else, disp('cell1 false'); end
catch err
  disp(err.message);
end
try
  if struct('a', 1), disp('struct true'); else, disp('struct false'); end
catch err
  disp(err.message);
end
try
  if @sin, disp('handle true'); else, disp('handle false'); end
catch err
  disp(err.message);
end
try
  if NaN, disp('nan true'); else, disp('nan false'); end
catch err
  disp(err.message);
end
try
  if [1 NaN], disp('nanvec true'); else, disp('nanvec false'); end
catch err
  disp(err.message);
end
try
  n = 0;
  while NaN, n++; if n > 2, break; end, end
  disp(n);
catch err
  disp(err.message);
end
try
  if 1 + 2i, disp('complex true'); else, disp('complex false'); end
catch err
  disp(err.message);
end
try
  if 1i, disp('imag true'); else, disp('imag false'); end
catch err
  disp(err.message);
end
try, logical(NaN), catch err, disp(err.message); end
try, logical([1 NaN]), catch err, disp(err.message); end
try, logical({1}), catch err, disp(err.message); end
try, logical('a'), catch err, disp(err.message); end
try, true(NaN), catch err, disp(err.message); end
if int8(0), disp('int true'); else, disp('int false'); end
if single(0.5), disp('single true'); else, disp('single false'); end
if zeros(0, 3), disp('0x3 true'); else, disp('0x3 false'); end
printf("done\n");
