% binary search tree stored in a struct array, with recursive traversal
1;
function tree = bst_insert(tree, key)
  node = struct('key', key, 'left', 0, 'right', 0);
  if isempty(tree)
    tree = node;
    return;
  end
  cur = 1;
  while true
    if key < tree(cur).key
      if tree(cur).left == 0
        tree(end+1) = node;
        tree(cur).left = numel(tree);
        return;
      end
      cur = tree(cur).left;
    elseif key > tree(cur).key
      if tree(cur).right == 0
        tree(end+1) = node;
        tree(cur).right = numel(tree);
        return;
      end
      cur = tree(cur).right;
    else
      return;
    end
  end
end
function out = bst_inorder(tree, idx)
  if idx == 0
    out = [];
    return;
  end
  out = [bst_inorder(tree, tree(idx).left), tree(idx).key, bst_inorder(tree, tree(idx).right)];
end
function h = bst_height(tree, idx)
  if idx == 0
    h = 0;
  else
    h = 1 + max(bst_height(tree, tree(idx).left), bst_height(tree, tree(idx).right));
  end
end
function [found, steps] = bst_find(tree, key)
  cur = 1; steps = 0; found = false;
  while cur != 0
    steps++;
    if key == tree(cur).key
      found = true;
      return;
    elseif key < tree(cur).key
      cur = tree(cur).left;
    else
      cur = tree(cur).right;
    end
  end
end
tree = struct('key', {}, 'left', {}, 'right', {});
for key = [50 30 70 20 40 60 80 30 65]
  tree = bst_insert(tree, key);
end
n = numel(tree)
root = tree(1)
sorted = bst_inorder(tree, 1)
height = bst_height(tree, 1)
[f, steps] = bst_find(tree, 65)
[f, steps] = bst_find(tree, 99)
keys = [tree.key]
lefts = [tree.left]
rights = [tree.right]
leaves = keys(lefts == 0 & rights == 0)
smallest = tree(1);
while smallest.left != 0
  smallest = tree(smallest.left);
end
smallest.key
chain = struct('key', {}, 'left', {}, 'right', {});
for key = 1:6
  chain = bst_insert(chain, key);
end
bst_height(chain, 1)
issorted(bst_inorder(chain, 1))
printf("done\n");
