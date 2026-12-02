1;
% information carried by caught errors
function fail_with(id, msg)
  error(id, msg);
end
try
  fail_with("Demo:first", "first message");
catch err
  printf("%s | %s\n", err.identifier, err.message);
end
try
  error("Demo:fmt", "%d apples and %s", 3, "pears");
catch err
  disp(err.message);
end
try
  error("no identifier here: %d", 5);
catch err
  printf("[%s] [%s]\n", err.identifier, err.message);
end
msg = "";
try
  error("Outer:id", "outer");
catch err
  msg = err.message;
end
disp(msg);
try
  x = [1 2 3];
  y = x(7);
catch err
  disp(err.identifier);
end
