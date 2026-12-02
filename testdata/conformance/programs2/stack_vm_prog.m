% tiny stack-based virtual machine interpreter
1;
function [out, steps] = run_vm(prog, maxsteps)
  stack = [];
  out = [];
  pc = 1;
  steps = 0;
  mem = zeros(1, 4);
  while pc <= rows(prog)
    steps++;
    if steps > maxsteps
      error('Vm:limit', 'step limit exceeded');
    end
    op = prog{pc, 1};
    arg = prog{pc, 2};
    pc++;
    switch op
      case 'push'
        stack(end+1) = arg;
      case 'pop'
        stack(end) = [];
      case 'add'
        stack(end-1) = stack(end-1) + stack(end); stack(end) = [];
      case 'sub'
        stack(end-1) = stack(end-1) - stack(end); stack(end) = [];
      case 'mul'
        stack(end-1) = stack(end-1) * stack(end); stack(end) = [];
      case 'dup'
        stack(end+1) = stack(end);
      case 'load'
        stack(end+1) = mem(arg);
      case 'store'
        mem(arg) = stack(end); stack(end) = [];
      case 'jmp'
        pc = arg;
      case 'jz'
        v = stack(end); stack(end) = [];
        if v == 0, pc = arg; end
      case 'print'
        out(end+1) = stack(end); stack(end) = [];
      case 'halt'
        return;
      otherwise
        error('Vm:badop', 'unknown opcode %s', op);
    end
  end
end
arith = {'push', 2; 'push', 3; 'add', []; 'push', 4; 'mul', []; 'print', []; 'halt', []};
[out, steps] = run_vm(arith, 100)
countdown = {'push', 5; 'store', 1; 'load', 1; 'print', []; 'load', 1; 'push', 1; 'sub', []; 'dup', []; 'store', 1; 'jz', 12; 'jmp', 3; 'halt', []};
[out, steps] = run_vm(countdown, 1000)
fact = {'push', 1; 'store', 2; 'push', 6; 'store', 1; ...
        'load', 1; 'jz', 17; ...
        'load', 2; 'load', 1; 'mul', []; 'store', 2; ...
        'load', 1; 'push', 1; 'sub', []; 'store', 1; ...
        'jmp', 5; 'halt', []; ...
        'load', 2; 'print', []; 'halt', []};
size(fact)
[out, steps] = run_vm(fact, 1000)
loop_forever = {'jmp', 1};
try
  run_vm(loop_forever, 50);
catch err
  printf("%s: %s\n", err.identifier, err.message);
end
try
  run_vm({'bogus', []}, 10);
catch err
  printf("%s: %s\n", err.identifier, err.message);
end
try
  run_vm({'pop', []}, 10);
catch err
  disp(class(err.message));
end
ops = unique(fact(:, 1))'
histogram = cellfun(@(o) sum(strcmp(fact(:, 1), o)), ops)
nargs = sum(!cellfun(@isempty, fact(:, 2)))
squares = cell(0, 2);
for n = 1:4
  squares(end+1:end+4, :) = {'push', n; 'dup', []; 'mul', []; 'print', []};
end
out = run_vm(squares, 100)
printf("done\n");
