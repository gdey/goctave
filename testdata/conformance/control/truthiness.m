1;
% which values count as true in conditions
function check(label, v)
  if v
    printf("%s: true\n", label);
  else
    printf("%s: false\n", label);
  end
end
check("1", 1);
check("0", 0);
check("-1", -1);
check("0.1", 0.1);
check("all ones", [1 1 1]);
check("one zero", [1 0 1]);
check("empty", []);
check("matrix ones", ones(2, 2));
check("matrix with zero", [1 1; 0 1]);
check("string", "hello");
check("empty string", "");
check("char zero digit", "0");
check("true", true);
check("logical array", [true false]);
check("Inf", Inf);
check("int8 zero", int8(0));
check("complex", 1i);
k = 3;
while k
  k--;
end
printf("%d\n", k);
