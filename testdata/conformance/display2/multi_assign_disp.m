% display order for multiple assignment
[a, b] = deal(1, 2)
[p, q, r] = deal('x', [1 2], {3})
[m, k] = max([3 9 4])
[rr, cc] = size(zeros(2, 5))
[s1, s2] = deal(7);
s1, s2
[u, ~] = deal(1, 2)
[~, w] = deal(1, 2)
c = cell(1, 2);
[c{:}] = deal(0)
st = struct('f', {1, 2});
[st.f] = deal('z')
[v(1), v(2)] = deal(5, 6)
x = y = 3
printf("done\n");
