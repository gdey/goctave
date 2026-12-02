1;
% a small tokenizer written as a state machine with switch
function tokens = tokenize(s)
  tokens = {};
  state = "start";
  cur = "";
  s = [s " "];
  for ch = s
    switch state
      case "start"
        if isdigit(ch)
          state = "number";
          cur = ch;
        elseif isalpha(ch)
          state = "word";
          cur = ch;
        elseif any(ch == "+-*/()")
          tokens{end + 1} = ["op:" ch];
        end
      case "number"
        if isdigit(ch) || ch == "."
          cur = [cur ch];
        else
          tokens{end + 1} = ["num:" cur];
          state = "start";
          if any(ch == "+-*/()")
            tokens{end + 1} = ["op:" ch];
          end
        end
      case "word"
        if isalnum(ch)
          cur = [cur ch];
        else
          tokens{end + 1} = ["id:" cur];
          state = "start";
          if any(ch == "+-*/()")
            tokens{end + 1} = ["op:" ch];
          end
        end
    end
  end
end
t = tokenize("x1 + 42*(rate - 3.5)");
printf("%d tokens\n", numel(t));
printf("%s\n", t{:});
light = "green";
for tick = 1:7
  switch light
    case "green"
      next = "yellow";
    case "yellow"
      next = "red";
    case "red"
      next = "green";
  end
  printf("%s->%s ", light, next);
  light = next;
end
printf("\n");
