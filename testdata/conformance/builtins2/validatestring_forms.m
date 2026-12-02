% validatestring matching rules
try, a = validatestring('app', {'apple', 'pear'}), catch err, disp(err.message); end
try, b = validatestring('APP', {'apple', 'pear'}), catch err, disp(err.message); end
try, c = validatestring('pear', {'apple', 'pear'}), catch err, disp(err.message); end
try, d = validatestring('p', {'apple', 'pear'}), catch err, disp(err.message); end
try, f = validatestring('a', {'apple', 'apricot'}), catch err, disp(err.message); end
try, g = validatestring('ap', {'ap', 'apple'}), catch err, disp(err.message); end
try, h = validatestring('x', {'apple', 'pear'}), catch err, disp(err.message); end
try, k = validatestring('', {'apple', 'pear'}), catch err, disp(err.message); end
try, m = validatestring('apple', {}), catch err, disp(err.message); end
try, n = validatestring(5, {'apple'}), catch err, disp(err.message); end
try, p = validatestring('app', 'apple'), catch err, disp(err.message); end
try, q = validatestring('app', {'apple'}, 'myfn'), catch err, disp(err.message); end
try, r = validatestring('x', {'apple'}, 'myfn'), catch err, disp(err.message); end
try, s = validatestring('x', {'apple'}, 'myfn', 'ARG'), catch err, disp(err.message); end
try, t = validatestring('x', {'apple'}, 'myfn', 'ARG', 2), catch err, disp(err.message); end
try, u = validatestring('apple pie', {'apple', 'apple pie'}), catch err, disp(err.message); end
try, v = validatestring('app', {'apple', 'application'}), catch err, disp(err.message); end
try, w = validatestring('app', {'app', 'APP'}), catch err, disp(err.message); end
try, x = validatestring('r', {'red', 'green'}), catch err, disp(err.message); end
try, y = validatestring('gre', {'red', 'green', 'grey'}), catch err, disp(err.message); end
printf("done\n");
