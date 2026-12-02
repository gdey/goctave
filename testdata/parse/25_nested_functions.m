function out = nested_functions_demo(n)
  total = 0;
  log = {};

  function add(v)
    total += v;
    record(sprintf('add %d', v));
  end

  function record(msg)
    log{end+1} = msg;
  end

  for i = 1:n
    add(i);
  end
  out = struct('total', total, 'log', {log});
  out.counter = make_counter();
end

function h = make_counter()
  count = 0;
  h = @step;
  function c = step()
    count++;
    c = count;
  end
end
