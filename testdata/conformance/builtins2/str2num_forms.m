% str2num on many strings
try, a = str2num('42'), catch err, disp(err.message); end
try, b = str2num('3.14'), catch err, disp(err.message); end
try, c = str2num('1e3'), catch err, disp(err.message); end
try, d = str2num('[1 2 3]'), catch err, disp(err.message); end
try, f = str2num('1 2 3'), catch err, disp(err.message); end
try, g = str2num('1,2,3'), catch err, disp(err.message); end
try, h = str2num('1;2;3'), catch err, disp(err.message); end
try, k = str2num('2+3'), catch err, disp(err.message); end
try, m = str2num('pi'), catch err, disp(err.message); end
try, n = str2num('Inf'), catch err, disp(err.message); end
try, p = str2num('nan'), catch err, disp(err.message); end
try, q = str2num('1+2i'), catch err, disp(err.message); end
try, r = str2num(''), catch err, disp(err.message); end
try, s = str2num('abc_not_defined_zz'), catch err, disp(err.message); end
try, t = str2num('1,222.5'), catch err, disp(err.message); end
try, u = str2num('  7  '), catch err, disp(err.message); end
try, v = str2num('true'), catch err, disp(err.message); end
try, w = str2num('0x1F'), catch err, disp(err.message); end
try, x = str2num('1e'), catch err, disp(err.message); end
try, y = str2num('[1 2; 3 4]'), catch err, disp(err.message); end
try, z = str2num('''text'''), catch err, disp(err.message); end
try, [val, ok] = str2num('5'), catch err, disp(err.message); end
try, [val, ok] = str2num('bad bad'), catch err, disp(err.message); end
try, str2num(['1 2'; '3 4']), catch err, disp(err.message); end
try, str2num(5), catch err, disp(err.message); end
try, str2num({'1'}), catch err, disp(err.message); end
try, str2num('1:5'), catch err, disp(err.message); end
try, str2num('.5'), catch err, disp(err.message); end
try, str2num('5.'), catch err, disp(err.message); end
try, str2num('-'), catch err, disp(err.message); end
try, str2num('1 +2'), catch err, disp(err.message); end
try, str2num('1 + 2'), catch err, disp(err.message); end
try, str2num('[1 -2]'), catch err, disp(err.message); end
try, str2num('{1}'), catch err, disp(err.message); end
try, class(str2num('int8(5)')), catch err, disp(err.message); end
printf("done\n");
