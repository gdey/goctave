% for loops over many kinds of values
for k = [1 2; 3 4], disp(k'); end
for k = {1, 'a', [1 2]}, disp(class(k)); disp(size(k)); end
for k = {1; 'a'}, disp(size(k)); end
for k = 'abc', printf("[%s]", k); end, printf("\n");
for k = [], disp('never'); end
for k = zeros(0, 3), printf("0x3 iter size %dx%d\n", size(k)); end
for k = zeros(3, 0), printf("3x0 iter size %dx%d\n", size(k)); end
for k = 5, disp(k); end
for k = 0:0.25:1, printf("%g ", k); end, printf("\n");
for k = reshape(1:8, 2, 2, 2), printf("%d%d ", k); end, printf("\n");
for k = (1:3)', printf("col iter size %dx%d\n", size(k)); end
for k = int8([1 2 3]), printf("%s ", class(k)); end, printf("\n");
for k = [true false], printf("%s ", class(k)); end, printf("\n");
for k = single([1.5 2.5]), printf("%s ", class(k)); end, printf("\n");
for k = [1+2i 3], disp(k); end
for k = 3:-1:1, printf("%d ", k); end, printf("\n");
for k = 1:0, disp('never'); end
for k = ['ab'; 'cd'], printf("[%s]", k'); end, printf("\n");
for k = {}, disp('never'); end
for k = cell(0, 3), printf("cell 0x3 iter\n"); end
s.a = 1; s.b = 'x';
try
  for k = s, disp(k); end
catch err
  disp(err.message);
end
t = struct('a', {1, 2});
try
  for k = t, disp(size(k)); end
catch err
  disp(err.message);
end
try
  for k = @sin, disp(class(k)); end
catch err
  disp(err.message);
end
for k = NaN, disp(k); end
for k = [Inf -Inf], disp(k); end
for k = "", disp('never'); end
printf("done\n");
