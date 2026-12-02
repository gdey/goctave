% printf, fprintf, puts, fputs, fdisp, disp writing to stdout
printf("plain\n");
printf("%d %s\n", 5, 'x');
printf('single quoted\n');
printf("%d\n", [1 2 3]);
printf("no newline");
printf("\n");
fprintf("fprintf only string\n");
fprintf('%d\n', 7);
fprintf(1, "to fid 1\n");
fprintf(1, '%s=%d\n', 'k', 3);
fprintf(stdout, "to stdout\n");
puts("puts line\n");
puts('puts single\n');
puts("\n");
fputs(stdout, "fputs line\n");
fdisp(stdout, [1 2 3]);
fdisp(stdout, 'text');
fdisp(stdout, {1, 'a'});
disp(5), disp('x')
fprintf("%s\n", 'abc', 'def');
fprintf("%d %d\n", 1, 2, 3);
fprintf("\n");
fprintf("%5.2f|%-8s|%03d\n", pi, 'ab', 7);
try, fprintf(), catch err, disp(err.message); end
try, printf(), catch err, disp(err.message); end
try, puts(), catch err, disp(err.message); end
try, fputs(stdout), catch err, disp(err.message); end
try, fdisp(stdout), catch err, disp(err.message); end
try, fprintf('%d\n'), catch err, disp(err.message); end
try, fprintf(""), catch err, disp(err.message); end
try, fprintf("\n"), catch err, disp(err.message); end
try, n = fprintf("counted\n"), catch err, disp(err.message); end
try, n = printf("x\n"), catch err, disp(err.message); end
try, fprintf([65 66 10]), catch err, disp(err.message); end
try, x = disp(5), catch err, disp(err.message); end
try, y = disp([1 2; 3 4]), catch err, disp(err.message); end
try, z = disp('abc'), catch err, disp(err.message); end
try, double(disp(5)), catch err, disp(err.message); end
try, fprintf(1, "\n"), catch err, disp(err.message); end
printf("done\n");
