% wrong-type arguments to string built-ins
try, strrep(1, 2, 3), catch err, disp(err.message); disp(err.identifier); end
try, upper(5), catch err, disp(err.message); end
try, lower({1}), catch err, disp(err.message); end
try, strcat(1, 2), catch err, disp(err.message); end
try, strcat({1}, 'a'), catch err, disp(err.message); end
try, strcat('a', {'b'}, 3), catch err, disp(err.message); end
try, num2str({}), catch err, disp(err.message); end
try, num2str(struct('a', 1)), catch err, disp(err.message); end
try, str2func(5), catch err, disp(err.message); end
try, feval(5), catch err, disp(err.message); end
try, strsplit(5), catch err, disp(err.message); end
try, strjoin('abc'), catch err, disp(err.message); end
try, strjoin({1, 2}), catch err, disp(err.message); end
try, strtrim(5), catch err, disp(err.message); end
try, regexprep(1, 'a', 'b'), catch err, disp(err.message); end
try, regexp('a', 5), catch err, disp(err.message); end
try, regexp('a', '('), catch err, disp(err.message); end
try, strfind(5, 'a'), catch err, disp(err.message); end
try, strfind('abc', 5), catch err, disp(err.message); end
try, str2double({1}), catch err, disp(err.message); end
try, sprintf(5), catch err, disp(err.message); end
try, sprintf({1}), catch err, disp(err.message); end
try, sprintf('%d', {1}), catch err, disp(err.message); end
try, sprintf('%d', struct('a', 1)), catch err, disp(err.message); end
try, mat2str({1}), catch err, disp(err.message); end
try, int2str('a'), catch err, disp(err.message); end
try, blanks(-1), catch err, disp(err.message); end
try, blanks('a'), catch err, disp(err.message); end
try, strtok(5), catch err, disp(err.message); end
try, fliplr(5), catch err, disp(err.message); end
try, validatestring(5, {'a'}), catch err, disp(err.message); end
try, dec2bin(-1.5), catch err, disp(err.message); end
try, hex2dec(5), catch err, disp(err.message); end
printf("done\n");
