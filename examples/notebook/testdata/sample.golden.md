# Fitting a line

A small notebook. The blocks share one workspace.

```octave {#data}
x = 0:5;
y = [1.1 2.9 5.2 7.1 8.8 11.2];
printf("%d points\n", numel(x));
```

```output {for=data}
6 points
```

Least squares with the backslash operator; the coefficients are shown as a
table because the block asks for `out=markdown`.

```octave {#fit out=markdown}
A = [x' ones(numel(x), 1)];
p = (A \ y')'
residuals = y - polyval(p, x);
worst = max(abs(residuals))
```

<!-- goctave:output for=fit -->
`p` =

| 1 | 2 |
|--:|--:|
| 2.0029 | 1.0429 |

`worst = 0.2543`
<!-- /goctave:output -->

```octave {#plot}
plot(x, y, 'o', x, polyval(p, x), '-');
title('Least-squares fit');
legend('data', 'fit', 'location', 'northwest');
```

<!-- goctave:figures for=plot -->
![Figure 1: Least-squares fit](sample.md.assets/plot-fig1.svg)
<!-- /goctave:figures -->

Random numbers are reproducible, because the seed is fixed:

```octave
r = round(100 * rand(1, 3))
```

```output {for=block-4}
r =

   37    7   60
```

A failing block keeps its output and shows the error; later blocks still run.

```octave {#broken}
disp('before');
undefined_thing(1)
```

```output {for=broken}
before
error: 'undefined_thing' undefined
```

```octave {#summary out=markdown}
s = struct('name', {'slope', 'intercept'}, 'value', {p(1), p(2)})
```

<!-- goctave:output for=summary -->
`s` =

| name | value |
|:--|--:|
| slope | 2.0029 |
| intercept | 1.0429 |
<!-- /goctave:output -->
