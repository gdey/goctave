% union-find with path compression and Kahn topological sort
1;
function [parent, r] = uf_find(parent, x)
  r = x;
  while parent(r) != r
    r = parent(r);
  end
  while parent(x) != r
    nxt = parent(x);
    parent(x) = r;
    x = nxt;
  end
end
function [parent, sz, merged] = uf_union(parent, sz, a, b)
  [parent, ra] = uf_find(parent, a);
  [parent, rb] = uf_find(parent, b);
  merged = ra != rb;
  if merged
    if sz(ra) < sz(rb)
      t = ra; ra = rb; rb = t;
    end
    parent(rb) = ra;
    sz(ra) += sz(rb);
  end
end
n = 8;
parent = 1:n;
sz = ones(1, n);
pairs = [1 2; 3 4; 2 3; 5 6; 1 4; 7 7; 6 5];
for k = 1:rows(pairs)
  [parent, sz, merged] = uf_union(parent, sz, pairs(k, 1), pairs(k, 2));
  printf("union(%d,%d) merged=%d\n", pairs(k, 1), pairs(k, 2), merged);
end
roots = zeros(1, n);
for x = 1:n
  [parent, roots(x)] = uf_find(parent, x);
end
roots
nsets = numel(unique(roots))
set_sizes = accumarray(roots(:), 1)';
set_sizes = set_sizes(set_sizes > 0)
edges = [1 2 4; 2 3 1; 1 3 3; 3 4 2; 4 5 7; 2 5 5];
edges = sortrows(edges, 3);
parent = 1:5; sz = ones(1, 5);
mst = zeros(0, 3);
for k = 1:rows(edges)
  [parent, sz, merged] = uf_union(parent, sz, edges(k, 1), edges(k, 2));
  if merged
    mst(end+1, :) = edges(k, :);
  end
end
mst
mst_weight = sum(mst(:, 3))
dag = zeros(6);
deps = [1 2; 1 3; 2 4; 3 4; 4 5; 6 3];
for k = 1:rows(deps)
  dag(deps(k, 1), deps(k, 2)) = 1;
end
indeg = sum(dag, 1);
ready = find(indeg == 0);
topo = [];
while !isempty(ready)
  v = ready(1);
  ready(1) = [];
  topo(end+1) = v;
  for w = find(dag(v, :))
    indeg(w) -= 1;
    if indeg(w) == 0
      ready(end+1) = w;
    end
  end
end
topo
is_dag = numel(topo) == 6
pos(topo) = 1:6;
order_ok = all(pos(deps(:, 1)) < pos(deps(:, 2)))
printf("done\n");
