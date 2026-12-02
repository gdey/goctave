% element-wise operators and broadcasting
a = [1 2 3];
b = [4 5 6];
disp(a .* b);
disp(b ./ a);
disp(a .^ 2);
disp(2 .^ a);
disp(a .\ b);
disp(a + 10);
disp(10 - a);
disp(a * 2);
disp(b / 2);
disp(2 ./ [1 2 4]);
m = [1 2 3] + [10; 20];
disp(m);
printf("%d %d\n", size(m));
disp([1 2; 3 4] .* [10 100]);
disp([1 2; 3 4] - [1; 3]);
disp(-a);
try
  c = a + [1 2];
catch err
  disp(err.message);
end
try
  c = a - [1 2];
catch err
  disp(err.message);
end
