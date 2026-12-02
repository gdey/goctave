% containers.Map with numeric keys and typed values
try, m = containers.Map('KeyType', 'double', 'ValueType', 'any'), catch err, disp(err.message); end
try, m(3) = 'three'; catch err, disp(err.message); end
try, m(1) = 'one'; catch err, disp(err.message); end
try, m(2.5) = 'frac'; catch err, disp(err.message); end
try, keys(m), catch err, disp(err.message); end
try, values(m), catch err, disp(err.message); end
try, m(1), catch err, disp(err.message); end
try, m(2.5), catch err, disp(err.message); end
try, m(7), catch err, disp(err.message); end
try, isKey(m, 3), catch err, disp(err.message); end
try, isKey(m, {1, 9}), catch err, disp(err.message); end
try, m('a') = 1, catch err, disp(err.message); end
try, m.Count, catch err, disp(err.message); end
try, m2 = containers.Map([1 2 3], {'a', 'b', 'c'}); catch err, disp(err.message); end
try, m2(2), catch err, disp(err.message); end
try, keys(m2), catch err, disp(err.message); end
try, class(keys(m2){1}), catch err, disp(err.message); end
try, m3 = containers.Map('KeyType', 'char', 'ValueType', 'double'); catch err, disp(err.message); end
try, m3('a') = 5; catch err, disp(err.message); end
try, m3('a') += 1; catch err, disp(err.message); end
try, m3('a'), catch err, disp(err.message); end
try, m3('b') = 'text', catch err, disp(err.message); end
try, m3.ValueType, catch err, disp(err.message); end
try, m4 = containers.Map('KeyType', 'int32', 'ValueType', 'any'); catch err, disp(err.message); end
try, m4(5) = 1; catch err, disp(err.message); end
try, class(keys(m4){1}), catch err, disp(err.message); end
try, m5 = containers.Map('UniformValues', false); catch err, disp(err.message); end
try, m5('a') = {1, 2}; catch err, disp(err.message); end
try, class(m5('a')), catch err, disp(err.message); end
try, m6 = containers.Map({'a', 'b'}, {1, 'x'}, 'UniformValues', false); catch err, disp(err.message); end
try, values(m6), catch err, disp(err.message); end
try, m7 = containers.Map({'a', 'b'}, [1 2]); catch err, disp(err.message); end
try, m7.ValueType, catch err, disp(err.message); end
try, cell2mat(values(m7)), catch err, disp(err.message); end
try, m8 = containers.Map('a', struct('f', 1)); catch err, disp(err.message); end
try, m8('a').f, catch err, disp(err.message); end
try, for k = keys(m7), printf("%s=%d\n", k{1}, m7(k{1})); end, catch err, disp(err.message); end
try, containers.Map('KeyType', 'bogus', 'ValueType', 'any'), catch err, disp(err.message); end
try, containers.Map(1, 2, 3), catch err, disp(err.message); end
printf("done\n");
