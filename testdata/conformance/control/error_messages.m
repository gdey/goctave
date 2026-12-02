% messages of common run-time errors
try
  y = no_such_variable;
catch err
  disp(err.message);
end
try
  y = [1 2] + [1 2 3];
catch err
  disp(err.message);
  disp(err.identifier);
end
try
  y = [1 2 3; 4 5 6] * [1 2 3; 4 5 6];
catch err
  disp(err.message);
end
x = [1 2 3];
try
  y = x(5);
catch err
  disp(err.message);
  disp(err.identifier);
end
A = magic(3);
try
  y = A(4, 1);
catch err
  disp(err.message);
end
try
  y = A(1, 7);
catch err
  disp(err.message);
end
try
  x(1:2) = [1 2 3];
catch err
  disp(err.message);
end
try
  y = no_such_function(1, 2);
catch err
  disp(err.message);
  disp(err.identifier);
end
