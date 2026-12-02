% state machines: traffic light, vending machine, simple tokenizer
1;
function [state, out] = vend(state, event)
  out = '';
  switch state.mode
    case 'idle'
      if strncmp(event, 'coin', 4)
        state.credit += str2double(event(5:end));
        if state.credit >= state.price
          state.mode = 'ready';
        end
      elseif strcmp(event, 'refund')
        out = sprintf('refund %d', state.credit);
        state.credit = 0;
      end
    case 'ready'
      if strcmp(event, 'push')
        out = sprintf('vend, change %d', state.credit - state.price);
        state.credit = 0;
        state.mode = 'idle';
        state.sold += 1;
      elseif strcmp(event, 'refund')
        out = sprintf('refund %d', state.credit);
        state.credit = 0;
        state.mode = 'idle';
      elseif strncmp(event, 'coin', 4)
        state.credit += str2double(event(5:end));
      end
  end
end
lights = {'green', 'yellow', 'red'};
durations = [3 1 2];
state = 1; timer = 0;
trace = '';
for tick = 1:12
  trace(end+1) = upper(lights{state}(1));
  timer++;
  if timer >= durations(state)
    state = mod(state, 3) + 1;
    timer = 0;
  end
end
trace
transitions = sum(diff(double(trace)) != 0)
next = struct('green', 'yellow', 'yellow', 'red', 'red', 'green');
s = 'red';
route = {s};
for k = 1:4
  s = next.(s);
  route{end+1} = s;
end
route
m = struct('mode', 'idle', 'credit', 0, 'price', 75, 'sold', 0);
events = {'push', 'coin25', 'coin25', 'push', 'coin50', 'push', 'coin100', 'refund', 'coin10', 'refund'};
for k = 1:numel(events)
  [m, out] = vend(m, events{k});
  disp(sprintf("%-8s -> %-5s credit=%3d %s", events{k}, m.mode, m.credit, out));
end
m
src = 'x1 = 42 + foo*(7-y)';
toks = {};
kinds = '';
k = 1;
while k <= numel(src)
  ch = src(k);
  if isspace(ch)
    k++;
    continue;
  end
  j = k;
  if isletter(ch)
    while j < numel(src) && (isletter(src(j+1)) || isdigit(src(j+1))), j++; end
    kinds(end+1) = 'I';
  elseif isdigit(ch)
    while j < numel(src) && isdigit(src(j+1)), j++; end
    kinds(end+1) = 'N';
  else
    kinds(end+1) = 'O';
  end
  toks{end+1} = src(k:j);
  k = j + 1;
end
toks
kinds
identifiers = toks(kinds == 'I')
numbers = str2double(toks(kinds == 'N'))
T = [2 1; 1 2];
st = 1;
for bit = [1 0 1 1 0 1]
  st = T(st, bit + 1);
end
parity_state = st
printf("done\n");
