% built-ins called with wrong argument counts
try, size(), catch err, disp(err.message); disp(err.identifier); end
try, numel(), catch err, disp(err.message); end
try, zeros(1, 2, 'a'), catch err, disp(err.message); end
try, ones('a'), catch err, disp(err.message); end
try, strrep('a'), catch err, disp(err.message); end
try, strrep('a', 'b'), catch err, disp(err.message); end
try, strrep('a', 'b', 'c', 'd'), catch err, disp(err.message); end
try, [a, b, c] = numel([1 2]), catch err, disp(err.message); end
try, sin(), catch err, disp(err.message); end
try, sin(1, 2), catch err, disp(err.message); end
try, [a, b] = sin(1), catch err, disp(err.message); end
try, length(), catch err, disp(err.message); end
try, length(1, 2), catch err, disp(err.message); end
try, numel(1, 2, 3), catch err, disp(err.message); end
try, strcat(), catch err, disp(err.message); end
try, upper(), catch err, disp(err.message); end
try, isempty(), catch err, disp(err.message); end
try, isempty(1, 2), catch err, disp(err.message); end
try, cell2mat(), catch err, disp(err.message); end
try, regexprep('a', 'b'), catch err, disp(err.message); end
try, regexprep('a'), catch err, disp(err.message); end
try, strsplit(), catch err, disp(err.message); end
try, num2str(), catch err, disp(err.message); end
try, max(), catch err, disp(err.message); end
try, [a, b, c] = size([1 2 3]); printf("%d %d %d\n", a, b, c); catch err, disp(err.message); end
try, [a, b, c] = max([1 2 3]), catch err, disp(err.message); end
try, mod(1), catch err, disp(err.message); end
try, abs(1, 2), catch err, disp(err.message); end
printf("done\n");
