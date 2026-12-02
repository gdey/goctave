% matrix literals and whitespace sensitivity
a = [1 2; 3 4];
printf("%d %d\n", size(a));
b = [a; 5 6];
printf("%d %d\n", size(b));
c = [a, [7; 8]];
printf("%d %d\n", size(c));
printf("%d\n", numel([1 -2]));
printf("%d\n", numel([1 - 2]));
printf("%d\n", numel([1 , -2]));
printf("%d\n", numel([1 -2 + 3]));
printf("%d\n", numel([1 +2]));
x = 3;
printf("%d\n", numel([x -1]));
printf("%d\n", numel([x - 1]));
printf("%d\n", numel([x-1]));
u = [1 2 3];
v = [4 5 6];
w = [u' v'];
printf("%d %d\n", size(w));
m = [1, 2
     3, 4];
printf("%d %d\n", size(m));
disp([1:3; 4:6]);
disp([u; v](2, 3));
try
  bad = [1 2; 3 4 5];
catch err
  disp(err.message);
end
try
  bad = [[1; 2], [3 4]];
catch err
  disp(err.message);
end
