% outer products and rank-one structure
u = [1; 2; 3];
v = [4 5];
O = u * v;
disp(O);
printf("%d %d %d\n", size(O), rank(O));
printf("%d\n", isequal(O, kron(u, v)));
w = [1 2 3];
printf("%d\n", w * u);
G = u * u';
disp(G);
printf("%d %d\n", trace(G), issymmetric(G));
c = cross([1 2 3], [4 5 6]);
printf("%d %d\n", dot(c, [1 2 3]), dot(c, [4 5 6]));
T = (1:3)' * (1:3);
disp(T);
printf("%d\n", sum(T(:)));
