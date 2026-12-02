% undefined functions: called with args, inside functions, in eval
1;
function r = uf_inner()
  r = uf_missing_fn(1, 2);
end
function r = uf_var()
  r = uf_missing_var + 1;
end
function uf_cmd()
  uf_missing_cmd;
end
try, y = nosuchfn(1, 2); catch err, disp(err.message); disp(err.identifier); end
try, nosuchfn(1), catch err, disp(err.message); end
try, nosuchfn('a'), catch err, disp(err.message); end
try, y = uf_inner(); catch err, disp(err.message); disp(err.identifier); end
try, y = uf_var(); catch err, disp(err.message); end
try, uf_cmd(); catch err, disp(err.message); end
try, eval('y = nosuchfn2(3);'); catch err, disp(err.message); end
try, eval('nosuchvar2'); catch err, disp(err.message); end
eval('zz = nosuchvar3;', 'disp(lasterr)');
try, feval('nosuchfn3', 1); catch err, disp(err.message); end
try, f = @nosuchfn4; f(1), catch err, disp(err.message); end
try, cellfun(@nosuchfn5, {1}), catch err, disp(err.message); end
try, cellfun('nosuchfn6', {1}), catch err, disp(err.message); end
try, y = str2func('nosuchfn7'); y(1), catch err, disp(err.message); end
try, arrayfun(@(v) nosuchfn8(v), 1:2), catch err, disp(err.message); end
printf("done\n");
