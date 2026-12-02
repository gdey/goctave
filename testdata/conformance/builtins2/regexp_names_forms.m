% named tokens and the names output
try, [tok, nm] = regexp('john 25', '(?<name>[a-z]+) (?<age>\d+)', 'tokens', 'names'), catch err, disp(err.message); end
try, nm = regexp('john 25', '(?<name>[a-z]+) (?<age>\d+)', 'names'), catch err, disp(err.message); end
try, nm.name, catch err, disp(err.message); end
try, nm.age, catch err, disp(err.message); end
try, class(nm), catch err, disp(err.message); end
try, size(nm), catch err, disp(err.message); end
try, nm2 = regexp('a1 b2 c3', '(?<letter>[a-z])(?<digit>\d)', 'names'), catch err, disp(err.message); end
try, size(nm2), catch err, disp(err.message); end
try, nm2(1), catch err, disp(err.message); end
try, nm2.letter, catch err, disp(err.message); end
try, class(nm2.letter), catch err, disp(err.message); end
try, nm3 = regexp('xyz', '(?<letter>[a-c])', 'names'), catch err, disp(err.message); end
try, size(nm3), catch err, disp(err.message); end
try, fieldnames(nm3), catch err, disp(err.message); end
try, nm4 = regexp('abc', 'b', 'names'), catch err, disp(err.message); end
try, isempty(fieldnames(nm4)), catch err, disp(err.message); end
try, nm5 = regexp('key=val', '(?<k>\w+)=(?<v>\w+)', 'names', 'once'), catch err, disp(err.message); end
try, nm6 = regexp('k1=v1,k2=v2', '(?<k>\w+)=(?<v>\w+)', 'names', 'once'), catch err, disp(err.message); end
try, t = regexp('key=val', '(?<k>\w+)=(?<v>\w+)', 'tokens'){1}, catch err, disp(err.message); end
try, nm7 = regexp('ab', '(?<x>a)(?<y>z)?', 'names'), catch err, disp(err.message); end
try, nm8 = regexp('2024-01-15', '(?<y>\d+)-(?<m>\d+)-(?<d>\d+)', 'names'), catch err, disp(err.message); end
try, str2double(nm8.m), catch err, disp(err.message); end
try, nm9 = regexp('aa', '(?<x>a)(?<x2>a)', 'names'), catch err, disp(err.message); end
try, nm10 = regexp('ab', '(?<x>a)(b)', 'names'), catch err, disp(err.message); end
printf("done\n");
