% NA (missing value) display in scalars and matrices
a = NA
b = [1 NA 3]
c = [1.5 NA]
d = [NA NaN Inf]
f = [NA; 1]
g = isna([1 NA NaN])
h = isnan([1 NA NaN])
k = NA + 1
m = single(NA)
n = {NA}
s.x = NA
printf("done\n");
