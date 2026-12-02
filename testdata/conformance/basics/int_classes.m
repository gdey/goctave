% class of mixed-type results
disp(class(int8(1) + 1));
disp(class(int8(1) * 2.5));
disp(class(single(1) + 1));
disp(class(true + true));
disp(class('a' + 1));
disp(class(int8(1) + true));
disp(class(1:3));
disp(class([int8(1) 2.7]));
x = [int8(1) 2.7];
printf("%d %d\n", x);
disp(class(uint16(5) + uint16(6)));
disp(class(single(1) + int8(1)));
disp(class(['a' 66]));
disp(['a' 66]);
disp(class([true 2]));
disp(class({}));
disp(class(@sin));
disp(class(struct()));
try
  y = int8(1) + int16(1);
catch err
  disp(err.message);
end
printf("%d\n", isinteger(int8(1)));
printf("%d\n", isinteger(1));
printf("%d\n", isfloat(single(1)));
