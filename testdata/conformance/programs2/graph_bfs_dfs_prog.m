% BFS and DFS on an adjacency matrix
1;
function order = bfs(adj, start)
  n = rows(adj);
  seen = false(1, n);
  queue = start;
  seen(start) = true;
  order = [];
  while !isempty(queue)
    v = queue(1);
    queue(1) = [];
    order(end+1) = v;
    for w = find(adj(v, :))
      if !seen(w)
        seen(w) = true;
        queue(end+1) = w;
      end
    end
  end
end
function [order, seen] = dfs(adj, v, order, seen)
  seen(v) = true;
  order(end+1) = v;
  for w = find(adj(v, :))
    if !seen(w)
      [order, seen] = dfs(adj, w, order, seen);
    end
  end
end
edges = [1 2; 1 3; 2 4; 3 4; 4 5; 6 7];
n = 7;
adj = zeros(n);
for k = 1:rows(edges)
  adj(edges(k, 1), edges(k, 2)) = 1;
  adj(edges(k, 2), edges(k, 1)) = 1;
end
adj
degree = sum(adj)
b = bfs(adj, 1)
[d, seen] = dfs(adj, 1, [], false(1, n));
d
seen
comp = zeros(1, n);
ncomp = 0;
for v = 1:n
  if comp(v) == 0
    ncomp++;
    comp(bfs(adj, v)) = ncomp;
  end
end
ncomp, comp
dist = -ones(1, n);
dist(1) = 0;
frontier = 1;
while !isempty(frontier)
  next = [];
  for v = frontier
    for w = find(adj(v, :))
      if dist(w) < 0
        dist(w) = dist(v) + 1;
        next(end+1) = w;
      end
    end
  end
  frontier = next;
end
dist
paths2 = adj^2;
two_step_1_to_4 = paths2(1, 4)
reach = (eye(n) + adj)^n > 0;
connected_1_5 = reach(1, 5)
connected_1_6 = reach(1, 6)
is_symmetric = isequal(adj, adj')
nedges = nnz(triu(adj))
printf("done\n");
