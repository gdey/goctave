% complex values containing NaN and Inf
a = complex(NaN, 1)
b = complex(1, NaN)
c = complex(Inf, -Inf)
d = complex(NaN, NaN)
f = [1+2i NaN]
g = [1+2i Inf]
h = [complex(1, Inf) 2]
k = complex(0, Inf)
m = [1.5+2i; NaN]
n = Inf * 1i
p = Inf * (1 + 1i)
q = complex(NA, 1)
printf("done\n");
