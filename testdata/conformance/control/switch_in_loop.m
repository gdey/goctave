% break inside switch leaves the enclosing loop
for k = 1:5
  switch k
    case 2
      continue;
    case 4
      break;
    otherwise
      printf("k=%d\n", k);
  end
end
printf("after %d\n", k);
state = "start";
steps = 0;
while !strcmp(state, "done")
  steps++;
  switch state
    case "start"
      state = "middle";
    case "middle"
      state = "end";
    case "end"
      state = "done";
  end
  printf("%d %s\n", steps, state);
end
