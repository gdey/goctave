% strtrim and deblank on strings, char matrices and cellstr
a = ['[' strtrim('  ab  ') ']']
b = ['[' deblank('  ab  ') ']']
c = ['[' strtrim("\t ab \n") ']']
d = strtrim({' a ', 'b  ', '  c'})
f = deblank({' a ', 'b  ', '  c'})
g = size(strtrim('   '))
h = size(deblank('   '))
k = size(strtrim(''))
m = strtrim(['  ab  '; ' cd   '])
n = size(strtrim(['  ab  '; ' cd   ']))
p = deblank(['ab  '; 'c   '])
q = size(deblank(['ab  '; 'c   ']))
try, r = strtrim(5), catch err, disp(err.message); end
try, s = deblank(5), catch err, disp(err.message); end
try, t = strtrim({1, ' a '}), catch err, disp(err.message); end
try, u = deblank({1, ' a '}), catch err, disp(err.message); end
try, v = strtrim({' a ', {' b '}}), catch err, disp(err.message); end
try, w = double(strtrim(['a' 0 ' '])), catch err, disp(err.message); end
try, x = double(deblank(['a' 0 ' '])), catch err, disp(err.message); end
try, y = strtrim([]), catch err, disp(err.message); end
try, z = deblank([]), catch err, disp(err.message); end
try, size(strtrim(zeros(0, 3))), catch err, disp(err.message); end
try, strtrim({}), catch err, disp(err.message); end
try, strtrim('a b'), catch err, disp(err.message); end
try, strtrim(" \v\f a"), catch err, disp(err.message); end
try, double(strtrim([' a' char(160)])), catch err, disp(err.message); end
try, deblank(''), catch err, disp(err.message); end
try, size(deblank('')), catch err, disp(err.message); end
try, deblank({''}), catch err, disp(err.message); end
try, strtrim({'  '; ' x '}), catch err, disp(err.message); end
printf("done\n");
