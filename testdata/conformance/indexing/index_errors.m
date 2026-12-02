% errors raised by bad indices
x = [1 2 3];
try
  y = x(5);
catch err
  disp(err.message);
  disp(err.identifier);
end
try
  y = x(0);
catch err
  disp(err.identifier);
end
try
  y = x(1.5);
catch err
  disp(err.identifier);
end
A = [1 2; 3 4];
try
  y = A(3, 1);
catch err
  disp(err.message);
end
try
  y = A(1, 1, 2);
catch err
  disp(err.message);
end
c = {1, 2};
try
  y = c{3};
catch err
  disp("caught");
end
try
  y = reshape(1:6, 4, 2);
catch err
  disp(err.message);
end
try
  y = undefined_matrix(1, 2);
catch err
  disp(err.message);
end
