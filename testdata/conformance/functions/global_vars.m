1;
% global variables are shared only where declared
global counter
counter = 5;
function show_counter()
  global counter
  printf("counter=%d\n", counter);
end
function bump(n)
  global counter
  counter += n;
end
function r = local_only()
  counter = 99;
  r = counter;
end
show_counter();
bump(3);
show_counter();
printf("%d\n", local_only());
show_counter();
printf("%d\n", counter);
global settings
printf("%d\n", isempty(settings));
settings.depth = 2;
function r = get_depth()
  global settings
  r = settings.depth;
end
printf("%d\n", get_depth());
