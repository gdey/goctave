% cells whose elements are matrices of different kinds
a = {[1 2; 3 4], [1.5; 2.5]}
b = {eye(2)}
c = {zeros(2, 0)}
d = {magic(3), 'magic'}
f = {['ab'; 'cd']}
g = {int8([1 2; 3 4])}
h = {[1e5 1.5], [1e-5 1]}
k = {reshape(1:8, 2, 2, 2)}
m = {[true; false]}
n = {1:0}
printf("done\n");
