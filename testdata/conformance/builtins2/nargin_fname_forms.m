% nargin/nargout on function names and handles
1;
function r = nf_two(a, b)
  r = 1;
end
function varargout = nf_var(a, varargin)
  varargout{1} = 1;
end
function [a, b, c] = nf_three()
  a = 1; b = 2; c = 3;
end
function nf_none()
end
try, a = nargin('nf_two'), catch err, disp(err.message); end
try, b = nargout('nf_two'), catch err, disp(err.message); end
try, c = nargin('nf_var'), catch err, disp(err.message); end
try, d = nargout('nf_var'), catch err, disp(err.message); end
try, f = nargin('nf_three'), catch err, disp(err.message); end
try, g = nargout('nf_three'), catch err, disp(err.message); end
try, h = nargin('nf_none'), catch err, disp(err.message); end
try, k = nargout('nf_none'), catch err, disp(err.message); end
try, m = nargin(@nf_two), catch err, disp(err.message); end
try, n = nargout(@nf_var), catch err, disp(err.message); end
try, p = nargin(@(x, y, z) x), catch err, disp(err.message); end
try, q = nargout(@(x) x), catch err, disp(err.message); end
try, r = nargin(@(varargin) 1), catch err, disp(err.message); end
try, s = nargin(@(a, varargin) 1), catch err, disp(err.message); end
try, t = nargin('size'), catch err, disp(err.message); end
try, u = nargout('size'), catch err, disp(err.message); end
try, v = nargin('sin'), catch err, disp(err.message); end
try, w = nargin(@sin), catch err, disp(err.message); end
try, x = nargin('nosuchfn_nf'), catch err, disp(err.message); end
try, y = nargin(5), catch err, disp(err.message); end
try, z = nargin(), catch err, disp(err.message); end
try, nargin('strrep'), catch err, disp(err.message); end
try, nargout('strrep'), catch err, disp(err.message); end
try, nargin('strsplit'), catch err, disp(err.message); end
try, nargin('fliplr'), catch err, disp(err.message); end
try, nargout('fliplr'), catch err, disp(err.message); end
try, nargin(@() 1), catch err, disp(err.message); end
try, nargout(@() 1), catch err, disp(err.message); end
printf("done\n");
