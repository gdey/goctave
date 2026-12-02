# Fitting a line

A small notebook. The blocks share one workspace.

```octave {#data}
x = 0:5;
y = [1.1 2.9 5.2 7.1 8.8 11.2];
printf("%d points\n", numel(x));
```

Least squares with the backslash operator; the coefficients are shown as a
table because the block asks for `out=markdown`.

```octave {#fit out=markdown}
A = [x' ones(numel(x), 1)];
p = (A \ y')'
residuals = y - polyval(p, x);
worst = max(abs(residuals))
```

```octave {#plot}
plot(x, y, 'o', x, polyval(p, x), '-');
title('Least-squares fit');
legend('data', 'fit', 'location', 'northwest');
```

Random numbers are reproducible, because the seed is fixed:

```octave
r = round(100 * rand(1, 3))
```

A failing block keeps its output and shows the error; later blocks still run.

```octave {#broken}
disp('before');
undefined_thing(1)
```

```octave {#summary out=markdown}
s = struct('name', {'slope', 'intercept'}, 'value', {p(1), p(2)})
```
