% try / catch forms
try
  error("simple failure");
catch err
  disp(err.message);
end
try
  error("Value %d is bad: %s", 3, "xyz");
catch err
  disp(err.message);
end
try
  error("MyPkg:myid", "Value %d bad", 3);
catch err
  disp(err.message);
  disp(err.identifier);
end
try
  x = 1;
  disp("no error");
catch
  disp("not printed");
end
try
  error("anonymous catch");
catch
  disp("caught without identifier");
end
try
  error("first");
catch e1
  try
    error("second");
  catch e2
    printf("%s then %s\n", e1.message, e2.message);
  end
end
try
  error("plain");
catch err
  printf("%d\n", isempty(err.identifier));
  disp(class(err.message));
end
try
  try
    error("Inner:id", "inner problem");
  catch err
    rethrow(err);
  end
catch outer
  printf("%s [%s]\n", outer.message, outer.identifier);
end
disp("after");
