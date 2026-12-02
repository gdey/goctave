% str2double on many strings and non-strings
try, a = str2double('42'), catch err, disp(err.message); end
try, b = str2double('3.14'), catch err, disp(err.message); end
try, c = str2double('1e3'), catch err, disp(err.message); end
try, d = str2double('1E-3'), catch err, disp(err.message); end
try, f = str2double('-5'), catch err, disp(err.message); end
try, g = str2double('+5'), catch err, disp(err.message); end
try, h = str2double('  7  '), catch err, disp(err.message); end
try, k = str2double('Inf'), catch err, disp(err.message); end
try, m = str2double('-inf'), catch err, disp(err.message); end
try, n = str2double('nan'), catch err, disp(err.message); end
try, p = str2double('NaN'), catch err, disp(err.message); end
try, q = str2double('1+2i'), catch err, disp(err.message); end
try, r = str2double('1 + 2i'), catch err, disp(err.message); end
try, s = str2double('2i'), catch err, disp(err.message); end
try, t = str2double('i'), catch err, disp(err.message); end
try, u = str2double('1,222.5'), catch err, disp(err.message); end
try, v = str2double('1,2'), catch err, disp(err.message); end
try, w = str2double('abc'), catch err, disp(err.message); end
try, x = str2double(''), catch err, disp(err.message); end
try, y = str2double('1 2'), catch err, disp(err.message); end
try, z = str2double('.5'), catch err, disp(err.message); end
try, str2double('5.'), catch err, disp(err.message); end
try, str2double('1e'), catch err, disp(err.message); end
try, str2double('1d3'), catch err, disp(err.message); end
try, str2double('0x1F'), catch err, disp(err.message); end
try, str2double('1.2.3'), catch err, disp(err.message); end
try, str2double('--5'), catch err, disp(err.message); end
try, str2double('1e+3'), catch err, disp(err.message); end
try, str2double('1e 3'), catch err, disp(err.message); end
try, str2double('infinity'), catch err, disp(err.message); end
try, str2double('Inf-2i'), catch err, disp(err.message); end
try, str2double('1-Infi'), catch err, disp(err.message); end
try, str2double('1j'), catch err, disp(err.message); end
try, str2double('3 + 4j'), catch err, disp(err.message); end
try, str2double('4i + 3'), catch err, disp(err.message); end
try, str2double('i2'), catch err, disp(err.message); end
try, str2double({'1', 'x', '2.5'}), catch err, disp(err.message); end
try, str2double({'1'; '2'}), catch err, disp(err.message); end
try, str2double({1, '2'}), catch err, disp(err.message); end
try, str2double(5), catch err, disp(err.message); end
try, str2double([1 2 3]), catch err, disp(err.message); end
try, str2double(true), catch err, disp(err.message); end
try, str2double({}), catch err, disp(err.message); end
try, str2double([]), catch err, disp(err.message); end
try, str2double(['12'; '34']), catch err, disp(err.message); end
try, str2double("1\n"), catch err, disp(err.message); end
try, str2double('1e400'), catch err, disp(err.message); end
try, str2double('-0'), catch err, disp(err.message); end
try, str2double('pi'), catch err, disp(err.message); end
try, str2double('1/2'), catch err, disp(err.message); end
try, class(str2double('1')), catch err, disp(err.message); end
printf("done\n");
