% 64-bit integers beyond 2^53 and in matrices
a = intmax('int64') - 1
b = int64(9007199254740993)
c = uint64(18446744073709551615) - 1
d = int64(2)^62
f = [intmax('int64') intmin('int64')]
g = [intmax('uint64'); 0]
h = int64(9007199254740992) + 1
k = intmax('int64') / 2
m = -intmax('int64')
n = idivide(intmax('int64'), int64(3))
printf("done\n");
