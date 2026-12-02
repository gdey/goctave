1;
% functions without return values and command-style calls
function hello()
  disp("hello");
end
function say(what)
  printf("say: %s\n", what);
end
function show_twice(x)
  disp(x);
  disp(x);
end
hello();
hello;
hello
say("paren");
say word
show_twice(7);
function noop()
end
noop();
noop
disp("end");
