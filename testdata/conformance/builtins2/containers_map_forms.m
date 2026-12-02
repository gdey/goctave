% containers.Map with char keys: construction, access, methods
try
  m = containers.Map()
catch err
  disp(err.message);
end
try, m('a') = 1; catch err, disp(err.message); end
try, m('b') = [1 2 3]; catch err, disp(err.message); end
try, m('c') = 'text'; catch err, disp(err.message); end
try, m, catch err, disp(err.message); end
try, m.Count, catch err, disp(err.message); end
try, m.length(), catch err, disp(err.message); end
try, length(m), catch err, disp(err.message); end
try, numel(m), catch err, disp(err.message); end
try, keys(m), catch err, disp(err.message); end
try, values(m), catch err, disp(err.message); end
try, m.keys(), catch err, disp(err.message); end
try, m('a'), catch err, disp(err.message); end
try, m('b'), catch err, disp(err.message); end
try, m('zz'), catch err, disp(err.message); end
try, isKey(m, 'a'), catch err, disp(err.message); end
try, isKey(m, 'zz'), catch err, disp(err.message); end
try, isKey(m, {'a', 'zz', 'c'}), catch err, disp(err.message); end
try, m.isKey('b'), catch err, disp(err.message); end
try, remove(m, 'a'); catch err, disp(err.message); end
try, m.Count, catch err, disp(err.message); end
try, keys(m), catch err, disp(err.message); end
try, remove(m, 'zz'), catch err, disp(err.message); end
try, values(m, {'b'}), catch err, disp(err.message); end
try, values(m, {'zz'}), catch err, disp(err.message); end
try, class(m), catch err, disp(err.message); end
try, m.KeyType, catch err, disp(err.message); end
try, m.ValueType, catch err, disp(err.message); end
try, isobject(m), catch err, disp(err.message); end
try, m2 = containers.Map({'x', 'y'}, {10, 20}); catch err, disp(err.message); end
try, m2('y'), catch err, disp(err.message); end
try, m3 = containers.Map('k', 5); catch err, disp(err.message); end
try, m3('k'), catch err, disp(err.message); end
try, m4 = containers.Map({'b', 'a', 'c'}, [2 1 3]); catch err, disp(err.message); end
try, keys(m4), catch err, disp(err.message); end
try, values(m4), catch err, disp(err.message); end
try, m5 = m4; m5('z') = 26; m4.Count, catch err, disp(err.message); end
try, m4.isKey('z'), catch err, disp(err.message); end
try, m(5), catch err, disp(err.message); end
try, m(5) = 1, catch err, disp(err.message); end
try, containers.Map({'a', 'b'}, {1}), catch err, disp(err.message); end
try, isempty(containers.Map()), catch err, disp(err.message); end
try, size(m4), catch err, disp(err.message); end
printf("done\n");
