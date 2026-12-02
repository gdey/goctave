classdef (Sealed = true) Stack < handle
  % A simple LIFO stack.
  properties (Access = private)
    items = {};
    count = 0
  end
  properties (Constant)
    MaxSize = 1000;
  end
  properties
    name
  end
  events
    Overflow
  end
  methods
    function obj = Stack(name)
      if nargin > 0
        obj.name = name;
      end
    end
    function push(obj, value)
      if obj.count >= Stack.MaxSize
        error('Stack:overflow', 'stack "%s" is full', obj.name);
      end
      obj.count += 1;
      obj.items{obj.count} = value;
    end
    function value = pop(obj)
      if obj.count == 0
        error('Stack:empty', 'stack is empty');
      end
      value = obj.items{obj.count};
      obj.items(obj.count) = [];
      obj.count -= 1;
    end
    function n = numel(obj)
      n = obj.count;
    end
    function set.name(obj, value)
      obj.name = char(value);
    end
    function disp(obj)
      printf('Stack "%s" with %d items\n', obj.name, obj.count);
      for i = obj.count:-1:1
        disp(obj.items{i});
      end
    end
  end
  methods (Static)
    function s = fromCell(c)
      s = Stack('from cell');
      for i = 1:numel(c)
        s.push(c{i});
      end
    end
  end
end
